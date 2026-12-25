package digitalocean

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/digitalocean/godo"
)

func serve(w http.ResponseWriter, body any, err error) {
	if err != nil {
		code := http.StatusUnprocessableEntity
		if IsNotFound(err) {
			code = http.StatusNotFound
		}
		w.WriteHeader(code)
		body = map[string]string{"message": err.Error()}
	}
	_ = json.NewEncoder(w).Encode(body)
}

const testRegion = "fra1"

func fakeHandler(api *fakeAPI) http.Handler {
	mux := http.NewServeMux()
	dropletRoutes(mux, api)
	volumeRoutes(mux, api)
	return mux
}

func dropletRoutes(mux *http.ServeMux, api *fakeAPI) {
	mux.HandleFunc("GET /v2/droplets", func(w http.ResponseWriter, r *http.Request) {
		var droplets []godo.Droplet
		var err error
		if name := r.URL.Query().Get("name"); name != "" {
			droplets, err = api.Droplets(r.Context(), name)
		} else {
			droplets, err = api.AllDroplets(r.Context())
		}
		serve(w, map[string]any{"droplets": droplets}, err)
	})
	mux.HandleFunc("POST /v2/droplets", func(w http.ResponseWriter, r *http.Request) {
		var raw struct {
			Name    string            `json:"name"`
			Volumes []json.RawMessage `json:"volumes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			serve(w, nil, err)
			return
		}
		create := &godo.DropletCreateRequest{Name: raw.Name}
		for _, volume := range raw.Volumes {
			var attach struct {
				ID string `json:"id"`
			}
			if bytes.HasPrefix(volume, []byte(`"`)) {
				_ = json.Unmarshal(volume, &attach.ID)
			} else {
				_ = json.Unmarshal(volume, &attach)
			}
			create.Volumes = append(create.Volumes, godo.DropletCreateVolume{ID: attach.ID})
		}
		serve(w, map[string]any{"droplet": godo.Droplet{}}, api.CreateDroplet(r.Context(), create))
	})
	mux.HandleFunc("DELETE /v2/droplets/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err == nil {
			err = api.DeleteDroplet(r.Context(), id)
		}
		serve(w, map[string]any{}, err)
	})
}

func volumeRoutes(mux *http.ServeMux, api *fakeAPI) {
	mux.HandleFunc("GET /v2/volumes", func(w http.ResponseWriter, r *http.Request) {
		var volumes []godo.Volume
		var err error
		if name := r.URL.Query().Get("name"); name != "" {
			volumes, err = api.Volumes(r.Context(), name)
		} else {
			volumes, err = api.AllVolumes(r.Context())
		}
		serve(w, map[string]any{"volumes": volumes}, err)
	})
	mux.HandleFunc("POST /v2/volumes", func(w http.ResponseWriter, r *http.Request) {
		req := &godo.VolumeCreateRequest{}
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			serve(w, nil, err)
			return
		}
		volume, err := api.CreateVolume(r.Context(), req)
		serve(w, map[string]any{"volume": volume}, err)
	})
	mux.HandleFunc("POST /v2/volumes/{id}/actions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DropletID int `json:"droplet_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			serve(w, nil, err)
			return
		}
		serve(w, map[string]any{}, api.DetachVolume(r.Context(), r.PathValue("id"), req.DropletID))
	})
	mux.HandleFunc("DELETE /v2/volumes/{id}", func(w http.ResponseWriter, r *http.Request) {
		serve(w, map[string]any{}, api.DeleteVolume(r.Context(), r.PathValue("id")))
	})
}

func TestLifecycleOverHTTP(t *testing.T) {
	fake := newFakeAPI()
	server := httptest.NewServer(fakeHandler(fake))
	t.Cleanup(server.Close)
	client, err := godo.New(server.Client(), godo.SetBaseURL(server.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}
	name := machinePrefix + "http"
	backoff := machine.Backoff{Initial: time.Millisecond, Max: time.Millisecond}
	engine := &machine.Engine{
		Driver: &Driver{
			API:        godoAPI{client: client},
			Name:       name,
			Region:     testRegion,
			DiskSizeGB: 30,
			Backoff:    backoff,
			Request: func() (*godo.DropletCreateRequest, error) {
				return &godo.DropletCreateRequest{Name: name, Region: testRegion}, nil
			},
		},
		MachineID: name,
		Folder:    t.TempDir(),
		Backoff:   backoff,
	}
	ctx := t.Context()
	want := func(status machine.Status) {
		t.Helper()
		got, err := engine.Status(ctx)
		if err != nil || got != status {
			t.Fatalf("status = %q, %v, want %s", got, err, status)
		}
	}
	for _, step := range []struct {
		do     func() error
		status machine.Status
	}{
		{func() error { return engine.Create(ctx) }, machine.StatusRunning},
		{func() error { return engine.Stop(ctx) }, machine.StatusStopped},
		{func() error { return engine.Start(ctx) }, machine.StatusRunning},
		{func() error { return engine.Delete(ctx) }, machine.StatusNotFound},
	} {
		if err := step.do(); err != nil {
			t.Fatal(err)
		}
		want(step.status)
	}
	if left := fake.billable(); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

func TestDeleteDoesNotGuessBetweenSameNames(t *testing.T) {
	name := machinePrefix + "twice"
	for kind, fake := range map[string]*fakeAPI{
		"volumes": {volumes: []*godo.Volume{{ID: "a", Name: name}, {ID: "b", Name: name}}},
		"droplets": {droplets: []*fakeDroplet{
			{ID: 1, Name: name},
			{ID: 2, Name: name},
		}},
	} {
		fake.failed, fake.lost, fake.hooks = map[string]int{}, map[string]int{}, map[string]func(){}
		volumes, droplets := len(fake.volumes), len(fake.droplets)
		engine := &machine.Engine{
			Driver:    &Driver{API: fake, Name: name},
			MachineID: name,
			Folder:    t.TempDir(),
		}
		if err := engine.Delete(t.Context()); !errors.Is(err, machine.ErrAmbiguous) {
			t.Fatalf("%s: delete = %v, want ErrAmbiguous", kind, err)
		}
		if len(fake.volumes) != volumes || len(fake.droplets) != droplets {
			t.Fatalf("%s: delete removed something", kind)
		}
	}
}
