package civo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/civo/civogo"
	"github.com/devsy-org/providers/civo/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
)

const (
	stepNetwork = "default-network"
	stepCreate  = "create-instance"
	stepDelete  = "delete-instance"
	stepList    = "list-instances"
)

type fakeCivo struct {
	mu        sync.Mutex
	seq       int
	instances []civogo.Instance
	fail      map[string]int
	lose      map[string]int
	hooks     map[string]func()
}

func newFakeCivo() *fakeCivo {
	return &fakeCivo{fail: map[string]int{}, lose: map[string]int{}, hooks: map[string]func(){}}
}

func (f *fakeCivo) add(hostname string) string {
	f.seq++
	id := fmt.Sprintf("i-%d", f.seq)
	f.instances = append(f.instances, civogo.Instance{
		ID:        id,
		Hostname:  hostname,
		Status:    "ACTIVE",
		CreatedAt: time.Unix(int64(f.seq), 0),
	})
	return id
}

func take(counts map[string]int, step string) bool {
	if counts[step] == 0 {
		return false
	}
	counts[step]--
	return true
}

func (f *fakeCivo) handle(step string, w http.ResponseWriter, action func() (int, any)) {
	f.runHook(step)
	f.mu.Lock()
	defer f.mu.Unlock()
	if take(f.fail, step) {
		http.Error(w, step+" failed on purpose", http.StatusInternalServerError)
		return
	}
	code, body := action()
	if take(f.lose, step) {
		http.Error(w, step+" reply lost on purpose", http.StatusBadGateway)
		return
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *fakeCivo) runHook(step string) {
	f.mu.Lock()
	hook := f.hooks[step]
	delete(f.hooks, step)
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
}

func (f *fakeCivo) setStatus(id, status string) (code int, body any) {
	for i := range f.instances {
		if f.instances[i].ID == id {
			f.instances[i].Status = status
			return http.StatusOK, civogo.SimpleResponse{Result: "success"}
		}
	}
	return http.StatusNotFound, nil
}

func (f *fakeCivo) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v2/networks", func(w http.ResponseWriter, _ *http.Request) {
		f.handle(stepNetwork, w, func() (int, any) {
			return http.StatusOK, []civogo.Network{{ID: "net-1", Default: true}}
		})
	})
	mux.HandleFunc("GET /v2/instances", func(w http.ResponseWriter, _ *http.Request) {
		f.handle(stepList, w, func() (int, any) {
			return http.StatusOK, civogo.PaginatedInstanceList{
				Page: 1, Pages: 1, Items: slices.Clone(f.instances),
			}
		})
	})
	mux.HandleFunc("POST /v2/instances", func(w http.ResponseWriter, r *http.Request) {
		var config civogo.InstanceConfig
		if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.handle(stepCreate, w, func() (int, any) {
			id := f.add(config.Hostname)
			f.instances[len(f.instances)-1].Tags = strings.Fields(config.TagsList)
			return http.StatusOK, civogo.Instance{ID: id, Hostname: config.Hostname}
		})
	})
	mux.HandleFunc("DELETE /v2/instances/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.handle(stepDelete, w, func() (int, any) {
			before := len(f.instances)
			f.instances = slices.DeleteFunc(f.instances, func(i civogo.Instance) bool {
				return i.ID == r.PathValue("id")
			})
			if len(f.instances) == before {
				return http.StatusNotFound, nil
			}
			return http.StatusOK, civogo.SimpleResponse{Result: "success"}
		})
	})
	mux.HandleFunc("PUT /v2/instances/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		status := "ACTIVE"
		if strings.HasSuffix(r.URL.Path, "/stop") {
			status = "SHUTOFF"
		}
		f.handle(r.PathValue("action")+"-instance", w, func() (int, any) {
			return f.setStatus(r.PathValue("id"), status)
		})
	})
	return mux
}

func newProvider(t *testing.T, url, machineID, folder string) *CivoProvider {
	t.Helper()
	client, err := civogo.NewClientWithURL("key", url, "LON1")
	if err != nil {
		t.Fatal(err)
	}
	return &CivoProvider{
		Client: client,
		Config: &options.Options{
			MachineID:     machinePrefix + machineID,
			MachineFolder: folder,
			MachineType:   "g3.small",
			Region:        "LON1",
		},
	}
}

func TestConformance(t *testing.T) {
	fake := newFakeCivo()
	server := httptest.NewServer(fake.handler())
	t.Cleanup(server.Close)

	locked := func(fn func()) {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fn()
	}
	legacy := func(_ *testing.T, machineID string) {
		locked(func() { fake.add(machinePrefix + machineID) })
	}

	machinetest.Conformance(t, machinetest.Harness{
		Engine: func(t *testing.T, machineID, folder string) *machine.Engine {
			t.Helper()
			engine := NewEngine(newProvider(t, server.URL, machineID, folder))
			engine.Backoff = machine.Backoff{Initial: time.Millisecond, Max: time.Millisecond}
			return engine
		},
		Billable: func(*testing.T) (ids []string) {
			locked(func() {
				for _, inst := range fake.instances {
					ids = append(ids, inst.ID)
				}
			})
			slices.Sort(ids)
			return ids
		},
		Legacy:    legacy,
		Duplicate: legacy,
		Faults: &machinetest.Faults{
			CreateSteps: []string{stepNetwork, stepCreate},
			DeleteSteps: []string{stepDelete},
			FindStep:    stepList,
			Fail:        func(step string) { locked(func() { fake.fail[step]++ }) },
			LoseReply:   func(step string) { locked(func() { fake.lose[step]++ }) },
			Interrupt: func(step string, cancel func()) {
				locked(func() { fake.hooks[step] = cancel })
			},
			Clear: func() {
				locked(func() {
					clear(fake.fail)
					clear(fake.lose)
					clear(fake.hooks)
				})
			},
		},
	})
}

func TestSimilarNamesAreSeparateMachines(t *testing.T) {
	fake := newFakeCivo()
	fake.add(machinePrefix + "dev-2")
	server := httptest.NewServer(fake.handler())
	t.Cleanup(server.Close)

	engine := NewEngine(newProvider(t, server.URL, "dev", t.TempDir()))
	status, err := engine.Status(t.Context())
	if err != nil || status != machine.StatusNotFound {
		t.Fatalf("status = %q, %v, want NotFound", status, err)
	}
	if err := engine.Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(fake.instances) != 1 {
		t.Fatal("deleting dev removed dev-2")
	}
}
