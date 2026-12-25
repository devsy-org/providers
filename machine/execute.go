package machine

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
)

type exitStatuser interface{ ExitStatus() int }

type exitCoder interface{ ExitCode() int }

func ExitCode(err error) (int, bool) {
	if err == nil {
		return 0, true
	}
	var status exitStatuser
	if errors.As(err, &status) {
		return status.ExitStatus(), true
	}
	var code exitCoder
	if errors.As(err, &code) {
		return code.ExitCode(), true
	}
	return 1, false
}

func SignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}
