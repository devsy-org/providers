package machine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const lockFile = "engine.lock"

func (e *Engine) lock(ctx context.Context) (func(), error) {
	if e.Folder == "" {
		return func() {}, nil
	}
	if err := os.MkdirAll(e.Folder, 0o700); err != nil {
		return nil, fmt.Errorf("lock machine %s: %w", e.MachineID, err)
	}
	file, err := os.OpenFile(filepath.Join(e.Folder, lockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock machine %s: %w", e.MachineID, err)
	}
	if err := e.acquire(ctx, file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("lock machine %s: %w", e.MachineID, err)
	}
	return func() { _ = file.Close() }, nil
}

func (e *Engine) acquire(ctx context.Context, file *os.File) error {
	for waiting := false; ; waiting = true {
		locked, err := tryLock(file)
		if err != nil || locked {
			return err
		}
		if !waiting {
			e.logf("waiting for another command on machine %s to finish", e.MachineID)
		}
		if err := sleep(ctx, min(e.Backoff.withDefaults().Initial, time.Second)); err != nil {
			return fmt.Errorf("another command is still running: %w", err)
		}
	}
}
