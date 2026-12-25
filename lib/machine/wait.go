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

func Wait(
	ctx context.Context,
	what string,
	timeout time.Duration,
	backoff Backoff,
	done func(ctx context.Context) (bool, error),
) error {
	backoff = backoff.withDefaults()
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	delay := backoff.Initial
	for {
		ok, err := done(waitCtx)
		if err != nil {
			return timeoutError(ctx, waitCtx, what, timeout, err)
		}
		if ok {
			return nil
		}
		if err := sleep(waitCtx, delay); err != nil {
			return timeoutError(ctx, waitCtx, what, timeout, err)
		}
		delay = backoff.next(delay)
	}
}

func timeoutError(parent, waitCtx context.Context, what string, timeout time.Duration, err error) error {
	if parent.Err() == nil && errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("timed out after %s waiting for %s", timeout, what)
	}
	return err
}

func Retry(
	ctx context.Context,
	attempts int,
	backoff Backoff,
	retryable func(error) bool,
	fn func(ctx context.Context) error,
) error {
	backoff = backoff.withDefaults()
	delay := backoff.Initial
	var err error
	for attempt := 1; ; attempt++ {
		err = fn(ctx)
		if err == nil || attempt >= attempts || retryable == nil || !retryable(err) {
			return err
		}
		if sleepErr := sleep(ctx, delay); sleepErr != nil {
			return errors.Join(err, sleepErr)
		}
		delay = backoff.next(delay)
	}
}
