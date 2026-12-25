//go:build windows

package machine

import "os"

func exitBySignal(_ os.Signal) {
	os.Exit(1)
}
