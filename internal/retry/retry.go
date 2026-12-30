package retry

import (
	"context"
	"time"
)

func Do(ctx context.Context, attempt func() (bool, error)) error {
	delays := [3]time.Duration{time.Second, 3 * time.Second, 5 * time.Second}

	for i := 0; ; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		again, err := attempt()
		if err == nil || !again || i == len(delays) {
			return err
		}

		timer := time.NewTimer(delays[i])
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}
