package hetzner

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

type fakeCloud struct {
	mu       sync.Mutex
	seq      int64
	servers  []*schema.Server
	volumes  []*schema.Volume
	keys     []*schema.SSHKey
	userData map[int64]string
	calls    []string
	failed   map[string]int
	lost     map[string]int
	codes    map[string]string
	hooks    map[string]func()
	url      string
}

func newFakeCloud(t *testing.T) *fakeCloud {
	t.Helper()
	f := &fakeCloud{
		userData: map[int64]string{},
		failed:   map[string]int{},
		lost:     map[string]int{},
		codes:    map[string]string{},
		hooks:    map[string]func(){},
	}
	mux := http.NewServeMux()
	f.route(mux, "GET /servers", "list_servers", f.listServers)
	f.route(mux, "POST /servers", "create_server", f.createServer)
	f.route(mux, "GET /servers/{id}", "get_server", f.getServer)
	f.route(mux, "DELETE /servers/{id}", "delete_server", f.deleteServer)
	f.route(mux, "POST /servers/{id}/actions/poweron", "poweron", f.power("running"))
	f.route(mux, "POST /servers/{id}/actions/shutdown", "shutdown", f.power("off"))
	f.route(mux, "GET /volumes", "list_volumes", f.listVolumes)
	f.route(mux, "POST /volumes", "create_volume", f.createVolume)
	f.route(mux, "GET /volumes/{id}", "get_volume", f.getVolume)
	f.route(mux, "DELETE /volumes/{id}", "delete_volume", f.deleteVolume)
	f.route(mux, "POST /volumes/{id}/actions/detach", "detach_volume", f.detachVolume)
	f.route(mux, "GET /ssh_keys", "list_keys", f.listKeys)
	f.route(mux, "POST /ssh_keys", "create_key", f.createKey)
	f.route(mux, "GET /ssh_keys/{id}", "get_key", f.getKey)
	f.route(mux, "DELETE /ssh_keys/{id}", "delete_key", f.deleteKey)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	f.url = server.URL
	return f
}

type response struct {
	status int
	code   string
	body   any
}

func ok(body any) response { return response{status: http.StatusOK, body: body} }

func created(body any) response { return response{status: http.StatusCreated, body: body} }

func failure(status int, code string) response { return response{status: status, code: code} }

func notFound() response { return failure(http.StatusNotFound, "not_found") }

func (f *fakeCloud) route(
	mux *http.ServeMux,
	pattern, step string,
	handle func(r *http.Request) response,
) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if hook := f.takeHook(step); hook != nil {
			hook()
		}
		out := f.answer(r, step, handle)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(out.status)
		if out.code != "" {
			out.body = map[string]any{"error": map[string]any{
				"code": out.code, "message": step + " failed on purpose",
			}}
		}
		_ = json.NewEncoder(w).Encode(out.body)
	})
}

func (f *fakeCloud) answer(
	r *http.Request,
	step string,
	handle func(r *http.Request) response,
) response {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, step)
	if r.Header.Get("Authorization") != "Bearer test-token" {
		return failure(http.StatusUnauthorized, "unauthorized")
	}
	if f.failed[step] > 0 {
		f.failed[step]--
		code := f.codes[step]
		if code == "" {
			code = "service_error"
		}
		return failure(http.StatusUnprocessableEntity, code)
	}
	out := handle(r)
	if out.code == "" && f.lost[step] > 0 {
		f.lost[step]--
		return failure(http.StatusInternalServerError, "service_error")
	}
	return out
}

func (f *fakeCloud) takeHook(step string) func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	hook := f.hooks[step]
	delete(f.hooks, step)
	return hook
}

func (f *fakeCloud) next() int64 {
	f.seq++
	return f.seq
}

func done() schema.Action {
	return schema.Action{ID: 1, Status: "success", Progress: 100}
}

func matches(r *http.Request, name string, labels map[string]string) bool {
	query := r.URL.Query()
	if wanted := query.Get("name"); wanted != "" && wanted != name {
		return false
	}
	selector := query.Get("label_selector")
	if selector == "" {
		return true
	}
	key, value, exact := strings.Cut(selector, "=")
	actual, present := labels[key]
	return present && (!exact || actual == value)
}

func id(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}

func (f *fakeCloud) server(r *http.Request) *schema.Server {
	for _, s := range f.servers {
		if s.ID == id(r) {
			return s
		}
	}
	return nil
}

func (f *fakeCloud) volume(wanted int64) *schema.Volume {
	for _, v := range f.volumes {
		if v.ID == wanted {
			return v
		}
	}
	return nil
}

func (f *fakeCloud) listServers(r *http.Request) response {
	out := schema.ServerListResponse{Servers: []schema.Server{}}
	for _, s := range f.servers {
		switch s.Status {
		case "initializing":
			s.Status = "starting"
		case "starting":
			s.Status = "running"
		}
		if matches(r, s.Name, s.Labels) {
			out.Servers = append(out.Servers, *s)
		}
	}
	return ok(out)
}

func (f *fakeCloud) createServer(r *http.Request) response {
	var req schema.ServerCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return failure(http.StatusBadRequest, "json_error")
	}
	if !complete(req) {
		return failure(http.StatusUnprocessableEntity, "invalid_input")
	}
	for _, s := range f.servers {
		if s.Name == req.Name {
			return failure(http.StatusConflict, "uniqueness_error")
		}
	}
	server := &schema.Server{
		ID:      f.next(),
		Name:    req.Name,
		Status:  "initializing",
		Created: time.Now(),
		Labels:  map[string]string{},
	}
	server.PublicNet.IPv4.IP = net.IPv4(192, 0, 2, 10).String()
	server.PublicNet.IPv6.IP = "2001:db8::/64"
	server.Location.Name = req.Location
	if req.Labels != nil {
		server.Labels = *req.Labels
	}
	if !f.attach(server, req.Volumes) {
		return failure(http.StatusUnprocessableEntity, "invalid_input")
	}
	f.servers = append(f.servers, server)
	f.userData[server.ID] = req.UserData
	return created(schema.ServerCreateResponse{Server: *server, Action: done()})
}

func complete(req schema.ServerCreateRequest) bool {
	required := []string{
		req.Name, req.ServerType.Name, req.Image.Name, req.Location, req.UserData,
	}
	return !slices.Contains(required, "") && len(req.SSHKeys) == 1
}

func (f *fakeCloud) attach(server *schema.Server, volumes []int64) bool {
	for _, volumeID := range volumes {
		volume := f.volume(volumeID)
		if volume == nil || volume.Server != nil ||
			volume.Location.Name != server.Location.Name {
			return false
		}
		volume.Server = &server.ID
		server.Volumes = append(server.Volumes, volumeID)
	}
	return true
}

func (f *fakeCloud) getServer(r *http.Request) response {
	if s := f.server(r); s != nil {
		return ok(schema.ServerGetResponse{Server: *s})
	}
	return notFound()
}

func (f *fakeCloud) deleteServer(r *http.Request) response {
	s := f.server(r)
	if s == nil {
		return notFound()
	}
	for _, volume := range f.volumes {
		if volume.Server != nil && *volume.Server == s.ID {
			volume.Server = nil
		}
	}
	f.servers = slices.DeleteFunc(f.servers, func(other *schema.Server) bool { return other == s })
	return ok(schema.ServerDeleteResponse{Action: done()})
}

func (f *fakeCloud) power(status string) func(r *http.Request) response {
	return func(r *http.Request) response {
		s := f.server(r)
		if s == nil {
			return notFound()
		}
		s.Status = status
		return created(map[string]any{"action": done()})
	}
}

func (f *fakeCloud) listVolumes(r *http.Request) response {
	out := schema.VolumeListResponse{Volumes: []schema.Volume{}}
	for _, v := range f.volumes {
		if matches(r, v.Name, v.Labels) {
			out.Volumes = append(out.Volumes, *v)
		}
	}
	return ok(out)
}

func (f *fakeCloud) createVolume(r *http.Request) response {
	var req schema.VolumeCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return failure(http.StatusBadRequest, "json_error")
	}
	if !completeVolume(req) {
		return failure(http.StatusUnprocessableEntity, "invalid_input")
	}
	for _, v := range f.volumes {
		if v.Name == req.Name {
			return failure(http.StatusConflict, "uniqueness_error")
		}
	}
	volume := &schema.Volume{
		ID: f.next(), Name: req.Name, Size: req.Size, Created: time.Now(), Format: req.Format,
		Labels: map[string]string{},
	}
	volume.Location.Name = req.Location.Name
	if req.Labels != nil {
		volume.Labels = *req.Labels
	}
	f.volumes = append(f.volumes, volume)
	action := done()
	return created(schema.VolumeCreateResponse{Volume: *volume, Action: &action})
}

func completeVolume(req schema.VolumeCreateRequest) bool {
	return req.Name != "" && req.Size >= 10 && req.Location != nil && req.Location.Name != ""
}

func (f *fakeCloud) getVolume(r *http.Request) response {
	if v := f.volume(id(r)); v != nil {
		return ok(schema.VolumeGetResponse{Volume: *v})
	}
	return notFound()
}

func (f *fakeCloud) detachVolume(r *http.Request) response {
	v := f.volume(id(r))
	if v == nil {
		return notFound()
	}
	v.Server = nil
	return created(map[string]any{"action": done()})
}

func (f *fakeCloud) deleteVolume(r *http.Request) response {
	v := f.volume(id(r))
	if v == nil {
		return notFound()
	}
	if v.Server != nil {
		return failure(http.StatusUnprocessableEntity, "protected")
	}
	f.volumes = slices.DeleteFunc(f.volumes, func(other *schema.Volume) bool { return other == v })
	return response{status: http.StatusNoContent}
}

func (f *fakeCloud) listKeys(r *http.Request) response {
	out := schema.SSHKeyListResponse{SSHKeys: []schema.SSHKey{}}
	for _, k := range f.keys {
		if matches(r, k.Name, k.Labels) {
			out.SSHKeys = append(out.SSHKeys, *k)
		}
	}
	return ok(out)
}

func (f *fakeCloud) createKey(r *http.Request) response {
	var req schema.SSHKeyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return failure(http.StatusBadRequest, "json_error")
	}
	for _, k := range f.keys {
		if k.Name == req.Name || k.PublicKey == req.PublicKey {
			return failure(http.StatusConflict, "uniqueness_error")
		}
	}
	key := &schema.SSHKey{
		ID: f.next(), Name: req.Name, PublicKey: req.PublicKey, Labels: map[string]string{},
	}
	if req.Labels != nil {
		key.Labels = *req.Labels
	}
	f.keys = append(f.keys, key)
	return created(schema.SSHKeyCreateResponse{SSHKey: *key})
}

func (f *fakeCloud) getKey(r *http.Request) response {
	for _, k := range f.keys {
		if k.ID == id(r) {
			return ok(schema.SSHKeyGetResponse{SSHKey: *k})
		}
	}
	return notFound()
}

func (f *fakeCloud) deleteKey(r *http.Request) response {
	before := len(f.keys)
	f.keys = slices.DeleteFunc(f.keys, func(k *schema.SSHKey) bool { return k.ID == id(r) })
	if len(f.keys) == before {
		return notFound()
	}
	return response{status: http.StatusNoContent}
}
