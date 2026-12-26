package aws

import (
	_ "embed"
	"strings"
)

var (
	//go:embed scripts/userdata.sh
	userDataScript string
	//go:embed scripts/data-volume.sh
	dataVolumeScript string
	//go:embed scripts/k3s.sh
	k3sScript string
	//go:embed scripts/hook-inline.sh
	inlineHookScript string
	//go:embed scripts/hook-s3.sh
	s3HookScript string
)

func renderScript(script string, placeholdersAndValues ...string) string {
	return strings.NewReplacer(placeholdersAndValues...).Replace(strings.TrimSuffix(script, "\n"))
}
