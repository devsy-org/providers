package hetzner

import (
	_ "embed"
	"strconv"
	"strings"
)

const (
	Username  = "devsy"
	readyFile = "/var/lib/devsy/ready"
)

//go:embed userdata.sh
var userDataSh string

func userData(publicKey string, volumeID int64) string {
	return strings.NewReplacer(
		"@VOLUME@", strconv.FormatInt(volumeID, 10),
		"@USER@", Username,
		"@PUBLIC_KEY@", strings.TrimSpace(publicKey),
		"@READY@", readyFile,
	).Replace(userDataSh)
}
