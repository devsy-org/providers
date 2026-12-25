package spectest

import (
	"context"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var placeholder = regexp.MustCompile(`@[A-Z_]+@`)

func Shell(t *testing.T, shell, script string) {
	t.Helper()

	if left := placeholder.FindAllString(script, -1); left != nil {
		t.Errorf("unreplaced placeholders: %v", left)
	}
	if runtime.GOOS == "windows" {
		return
	}

	cmd := exec.CommandContext(context.Background(), shell, "-n")
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%s -n: %v\n%s", shell, err, out)
	}
}
