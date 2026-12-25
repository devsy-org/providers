package machine

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Backoff struct {
	Initial time.Duration
	Max     time.Duration
}

type WaitSpec struct {
	What    string
	Timeout time.Duration
	Backoff Backoff
}

type RetrySpec struct {
	Attempts  int
	Backoff   Backoff
	Retryable func(error) bool
}

func Wait(ctx context.Context, spec WaitSpec, done func(ctx context.Context) (bool, error)) error {
	backoff := spec.Backoff.withDefaults()
	waitCtx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()
	timedOut := func(err error) error {
		if ctx.Err() == nil && errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("timed out after %s waiting for %s", spec.Timeout, spec.What)
		}
		return err
	}
	delay := backoff.Initial
	for {
		ok, err := done(waitCtx)
		if err != nil {
			return timedOut(err)
		}
		if ok {
			return nil
		}
		if err := sleep(waitCtx, delay); err != nil {
			return timedOut(err)
		}
		delay = backoff.next(delay)
	}
}

func Retry(ctx context.Context, spec RetrySpec, fn func(ctx context.Context) error) error {
	backoff := spec.Backoff.withDefaults()
	delay := backoff.Initial
	for attempt := 1; ; attempt++ {
		err := fn(ctx)
		if err == nil || attempt >= spec.Attempts || spec.Retryable == nil || !spec.Retryable(err) {
			return err
		}
		if sleepErr := sleep(ctx, delay); sleepErr != nil {
			return errors.Join(err, sleepErr)
		}
		delay = backoff.next(delay)
	}
}

func (b Backoff) withDefaults() Backoff {
	if b.Initial <= 0 {
		b.Initial = time.Second
	}
	if b.Max < b.Initial {
		b.Max = max(b.Initial, 10*time.Second)
	}
	return b
}

func (b Backoff) next(current time.Duration) time.Duration {
	return min(current*2, b.Max)
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
