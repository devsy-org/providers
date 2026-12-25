package gcloud

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/compute/apiv1/computepb"
	"github.com/devsy-org/providers/lib/machine"
	"github.com/devsy-org/providers/lib/machine/machinetest"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	stepInsert = "insert-instance"
	stepDelete = "delete-instance"
	stepGet    = "get-instance"
)

type fakeCompute struct {
	mu        sync.Mutex
	seq       uint64
	instances map[string]*computepb.Instance
	fail      map[string]int
	lose      map[string]int
	hooks     map[string]func()
}

func newFakeCompute() *fakeCompute {
	return &fakeCompute{
		instances: map[string]*computepb.Instance{},
		fail:      map[string]int{},
		lose:      map[string]int{},
		hooks:     map[string]func(){},
	}
}

func (f *fakeCompute) runHook(step string) {
	f.mu.Lock()
	hook := f.hooks[step]
	delete(f.hooks, step)
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
}

func (f *fakeCompute) exists(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.instances[name]
	return ok
}

func (f *fakeCompute) add(name string) uint64 {
	f.seq++
	f.instances[name] = &computepb.Instance{
		Id:                new(f.seq),
		Name:              new(name),
		Status:            new("RUNNING"),
		CreationTimestamp: new(time.Unix(int64(len(f.instances)), 0).Format(time.RFC3339)),
	}
	return f.seq
}

func take(counts map[string]int, step string) bool {
	if counts[step] == 0 {
		return false
	}
	counts[step]--
	return true
}

func reply(w http.ResponseWriter, message proto.Message) {
	raw, err := protojson.Marshal(message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(raw)
}

func fail(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": code, "message": message},
	})
}

func (f *fakeCompute) handle(
	step string,
	w http.ResponseWriter,
	action func() (proto.Message, bool),
) {
	f.runHook(step)
	f.mu.Lock()
	defer f.mu.Unlock()
	if take(f.fail, step) {
		fail(w, http.StatusBadRequest, step+" failed on purpose")
		return
	}
	message, found := action()
	if take(f.lose, step) {
		fail(w, http.StatusInternalServerError, step+" reply lost on purpose")
		return
	}
	if !found {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	reply(w, message)
}

func done(id uint64) *computepb.Operation {
	return &computepb.Operation{
		Name:     new("op-1"),
		Status:   computepb.Operation_DONE.Enum(),
		TargetId: new(id),
	}
}

func (f *fakeCompute) change(name string, fn func(*computepb.Instance)) (proto.Message, bool) {
	instance, ok := f.instances[name]
	if !ok {
		return nil, false
	}
	fn(instance)
	return done(instance.GetId()), true
}

func (f *fakeCompute) handler() http.Handler {
	const base = "/compute/v1/projects/{project}/zones/{zone}/instances"
	mux := http.NewServeMux()
	mux.HandleFunc(
		"GET /compute/v1/projects/{project}/zones/{zone}/operations/{operation}",
		func(w http.ResponseWriter, _ *http.Request) { reply(w, done(0)) },
	)
	mux.HandleFunc("GET "+base, func(w http.ResponseWriter, _ *http.Request) {
		f.handle("list-instances", w, func() (proto.Message, bool) {
			list := &computepb.InstanceList{}
			for _, name := range slices.Sorted(maps.Keys(f.instances)) {
				list.Items = append(list.Items, f.instances[name])
			}
			return list, true
		})
	})
	mux.HandleFunc("GET "+base+"/{name}", func(w http.ResponseWriter, r *http.Request) {
		f.handle(stepGet, w, func() (proto.Message, bool) {
			instance, ok := f.instances[r.PathValue("name")]
			return instance, ok
		})
	})
	mux.HandleFunc("POST "+base, func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		instance := &computepb.Instance{}
		if err == nil {
			err = protojson.Unmarshal(raw, instance)
		}
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		f.runHook(stepInsert)
		if f.exists(instance.GetName()) {
			fail(w, http.StatusConflict, "already exists")
			return
		}
		f.handle(stepInsert, w, func() (proto.Message, bool) {
			id := f.add(instance.GetName())
			f.instances[instance.GetName()].Labels = instance.GetLabels()
			return done(id), true
		})
	})
	mux.HandleFunc("DELETE "+base+"/{name}", func(w http.ResponseWriter, r *http.Request) {
		f.handle(stepDelete, w, func() (proto.Message, bool) {
			name := r.PathValue("name")
			message, ok := f.change(name, func(*computepb.Instance) {})
			delete(f.instances, name)
			return message, ok
		})
	})
	mux.HandleFunc("POST "+base+"/{name}/{action}", func(w http.ResponseWriter, r *http.Request) {
		status := "RUNNING"
		if r.PathValue("action") == "stop" {
			status = "TERMINATED"
		}
		f.handle(r.PathValue("action")+"-instance", w, func() (proto.Message, bool) {
			return f.change(r.PathValue("name"), func(i *computepb.Instance) {
				i.Status = new(status)
			})
		})
	})
	return mux
}

func newTestClient(t *testing.T, url string) *Client {
	t.Helper()
	client, err := NewClient(
		context.Background(),
		"project",
		"zone-a",
		option.WithEndpoint(url),
		option.WithoutAuthentication(),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestConformance(t *testing.T) {
	t.Setenv("KEY_FILE", "")
	t.Setenv("KEY", "")
	t.Setenv("GCLOUD_JSON_AUTH", "")
	fake := newFakeCompute()
	server := httptest.NewServer(fake.handler())
	t.Cleanup(server.Close)
	client := newTestClient(t, server.URL)

	locked := func(fn func()) {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fn()
	}

	machinetest.Conformance(t, machinetest.Harness{
		UniqueNames: true,
		Engine: func(t *testing.T, machineID, folder string) *machine.Engine {
			t.Helper()
			name := machinePrefix + machineID
			engine := NewEngine(&Driver{
				Client: client,
				Name:   name,
				Build: func() (*computepb.Instance, error) {
					return &computepb.Instance{Name: new(name)}, nil
				},
			}, folder)
			engine.Backoff = machine.Backoff{Initial: time.Millisecond, Max: time.Millisecond}
			return engine
		},
		Billable: func(*testing.T) (names []string) {
			locked(func() { names = slices.Sorted(maps.Keys(fake.instances)) })
			return names
		},
		Legacy: func(_ *testing.T, machineID string) {
			locked(func() { fake.add(machinePrefix + machineID) })
		},
		Faults: &machinetest.Faults{
			CreateSteps: []string{stepInsert},
			DeleteSteps: []string{stepDelete},
			FindStep:    stepGet,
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

func TestCreateLeavesAMachineThatAppearedMeanwhile(t *testing.T) {
	t.Setenv("KEY_FILE", "")
	t.Setenv("KEY", "")
	t.Setenv("GCLOUD_JSON_AUTH", "")
	fake := newFakeCompute()
	server := httptest.NewServer(fake.handler())
	t.Cleanup(server.Close)
	name := machinePrefix + "taken"
	fake.hooks[stepInsert] = func() {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fake.add(name)
	}
	engine := NewEngine(&Driver{
		Client: newTestClient(t, server.URL),
		Name:   name,
		Build: func() (*computepb.Instance, error) {
			return &computepb.Instance{Name: new(name)}, nil
		},
	}, t.TempDir())
	if err := engine.Create(t.Context()); !errors.Is(err, machine.ErrExists) {
		t.Fatalf("create returned %v, want ErrExists", err)
	}
	if !fake.exists(name) {
		t.Fatal("create removed a machine it did not make")
	}
}
