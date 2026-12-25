package machine

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
)

type exitStatuser interface{ ExitStatus() int }

type exitCoder interface{ ExitCode() int }

func ExitCode(err error) (int, bool) {
	var status exitStatuser
	if errors.As(err, &status) {
		return status.ExitStatus(), true
	}
	var code exitCoder
	if errors.As(err, &code) {
		return code.ExitCode(), true
	}
	return 0, false
}

type Shell struct {
	Fatal  func(err error)
	Errorf func(format string, args ...any)
	Debugf func(format string, args ...any)
	Stderr func(err error) []byte
}

func NotifyContext(
	parent context.Context,
) (ctx context.Context, received func() os.Signal, stop func()) {
	signalCtx, cancel := context.WithCancel(parent)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	var first atomic.Value
	go func() {
		select {
		case sig := <-signals:
			first.Store(sig)
			cancel()
		case <-signalCtx.Done():
		}
	}()
	received = func() os.Signal {
		if sig, ok := first.Load().(os.Signal); ok {
			return sig
		}
		return nil
	}
	return signalCtx, received, func() {
		signal.Stop(signals)
		cancel()
	}
}

func (s Shell) Run(execute func(ctx context.Context) error) {
	ctx, received, stop := NotifyContext(context.Background())
	err := execute(ctx)
	stop()
	if err == nil {
		return
	}
	if sig := received(); sig != nil && errors.Is(err, context.Canceled) {
		if errors.Is(err, ErrCleanupIncomplete) && s.Errorf != nil {
			s.Errorf("%v", err)
		}
		if s.Debugf != nil {
			s.Debugf("stopped by %s", sig)
		}
		exitBySignal(sig)
	}
	s.exit(err)
}

func (s Shell) exit(err error) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		s.fatal(err)
	}
	if code, ok := ExitCode(err); ok {
		if s.Stderr != nil && s.Errorf != nil {
			if output := s.Stderr(err); len(output) > 0 {
				s.Errorf("%s", output)
			}
		}
		os.Exit(code)
	}
	s.fatal(err)
}

func (s Shell) fatal(err error) {
	if s.Fatal != nil {
		s.Fatal(err)
	}
	os.Exit(1)
}
