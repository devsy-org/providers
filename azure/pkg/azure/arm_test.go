package azure

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/devsy-org/devsy/pkg/ssh"
	"github.com/devsy-org/providers/azure/pkg/options"
	"github.com/devsy-org/providers/lib/machine"
)

const errorCodeKey = "code"

type staticToken struct{}

func (staticToken) GetToken(
	context.Context,
	policy.TokenRequestOptions,
) (azcore.AccessToken, error) {
	return azcore.AccessToken{Token: "token", ExpiresOn: time.Now().Add(time.Hour)}, nil
}

type fakeARM struct {
	mu        sync.Mutex
	resources map[string]map[string]any
	power     string
	deny      bool
}

func respond(req *http.Request, code int, body any) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: code,
		Status:     http.StatusText(code),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(string(raw))),
		Request:    req,
	}, nil
}

func armError(req *http.Request, code int, name string) (*http.Response, error) {
	return respond(req, code, map[string]any{"error": map[string]any{errorCodeKey: name}})
}

func (f *fakeARM) Do(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deny {
		return armError(req, http.StatusForbidden, "AuthorizationFailed")
	}
	path := strings.ToLower(req.URL.Path)
	switch req.Method {
	case http.MethodPut:
		return f.put(req, path)
	case http.MethodDelete:
		delete(f.resources, path)
		return respond(req, http.StatusOK, map[string]any{})
	case http.MethodPost:
		f.power = "deallocated"
		if strings.HasSuffix(path, "/start") {
			f.power = "running"
		}
		return respond(req, http.StatusOK, map[string]any{})
	}
	return f.get(req, path)
}

func (f *fakeARM) get(req *http.Request, path string) (*http.Response, error) {
	if vm, ok := strings.CutSuffix(path, "/instanceview"); ok {
		if _, exists := f.resources[vm]; !exists {
			return armError(req, http.StatusNotFound, "ResourceNotFound")
		}
		return respond(req, http.StatusOK, map[string]any{"statuses": []map[string]any{
			{errorCodeKey: "ProvisioningState/succeeded"},
			{errorCodeKey: powerStateCode + f.power},
		}})
	}
	resource, ok := f.resources[path]
	if !ok {
		return armError(req, http.StatusNotFound, "ResourceNotFound")
	}
	return respond(req, http.StatusOK, resource)
}

func (f *fakeARM) put(req *http.Request, path string) (*http.Response, error) {
	resource := map[string]any{}
	if err := json.NewDecoder(req.Body).Decode(&resource); err != nil {
		return nil, err
	}
	properties, ok := resource["properties"].(map[string]any)
	if !ok {
		properties = map[string]any{}
	}
	properties["provisioningState"] = "Succeeded"
	resource["properties"] = properties
	resource["id"] = req.URL.Path
	resource["name"] = req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
	if strings.Contains(path, "/virtualmachines/") && !strings.Contains(path, "/roleassignments/") {
		resource["identity"] = map[string]any{"type": "SystemAssigned", "principalId": "p"}
		f.power = "running"
	}
	f.resources[path] = resource
	code := http.StatusOK
	if strings.Contains(path, "/roleassignments/") {
		code = http.StatusCreated
	}
	return respond(req, code, resource)
}

func (f *fakeARM) billable() (out []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for path := range f.resources {
		if !strings.Contains(path, "/roleassignments/") {
			out = append(out, path)
		}
	}
	return out
}

func newARMProvider(t *testing.T, fake *fakeARM) *AzureProvider {
	t.Helper()
	folder := t.TempDir()
	if _, err := ssh.GetPublicKeyBase(folder); err != nil {
		t.Fatal(err)
	}
	return &AzureProvider{
		Cred: staticToken{},
		ClientOptions: &arm.ClientOptions{
			Transport:             fake,
			Retry:                 policy.RetryOptions{MaxRetries: -1},
			DisableRPRegistration: true,
		},
		Config: &options.Options{
			MachineID:      machinePrefix + "arm",
			MachineFolder:  folder,
			ResourceGroup:  "group",
			SubscriptionID: "subscription",
			Zone:           "westeurope",
			MachineType:    "Standard_B2s",
			DiskType:       "Premium_LRS",
			DiskSizeGB:     30,
		},
	}
}

func TestLifecycleThroughAzureSDK(t *testing.T) {
	fake := &fakeARM{resources: map[string]map[string]any{}}
	engine := NewEngine(newARMProvider(t, fake))
	engine.Backoff = machine.Backoff{Initial: time.Millisecond, Max: time.Millisecond}
	ctx := t.Context()
	want := func(status machine.Status) {
		t.Helper()
		got, err := engine.Status(ctx)
		if err != nil || got != status {
			t.Fatalf("status = %q, %v, want %s", got, err, status)
		}
	}
	for _, step := range []struct {
		do     func(context.Context) error
		status machine.Status
	}{
		{engine.Create, machine.StatusRunning},
		{engine.Stop, machine.StatusStopped},
		{engine.Start, machine.StatusRunning},
		{engine.Delete, machine.StatusNotFound},
	} {
		if err := step.do(ctx); err != nil {
			t.Fatal(err)
		}
		want(step.status)
	}
	if left := fake.billable(); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

func TestSignInFailureIsNotNotFound(t *testing.T) {
	fake := &fakeARM{resources: map[string]map[string]any{}, deny: true}
	engine := NewEngine(newARMProvider(t, fake))
	if status, err := engine.Status(t.Context()); err == nil {
		t.Fatalf("status = %q with no error", status)
	}
	if err := engine.Delete(t.Context()); err == nil {
		t.Fatal("delete succeeded without access")
	}
}
