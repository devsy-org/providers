package msb

import (
	"slices"
	"testing"
)

func TestRootReachesTheGuestAsItsNumber(t *testing.T) {
	for user, want := range map[string]string{rootUser: "0", "vscode": "vscode", "1000:1000": "1000:1000"} {
		if got := runtimeArgs(Spec{User: user}); !slices.Equal(got, []string{"--user", want}) {
			t.Errorf("runtimeArgs(%q) = %q, want user %q", user, got, want)
		}
	}
}
