package retry

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDo(t *testing.T) {
	transient := errors.New("connection failed")
	last := fmt.Errorf("last attempt: %w", transient)

	for _, tt := range []struct {
		name      string
		deadline  time.Duration
		succeedAt int
		permanent bool
		wantTimes []time.Duration
		wantErr   error
	}{
		{
			name:      "success on first attempt",
			succeedAt: 1,
			wantTimes: []time.Duration{0},
		},
		{
			name:      "success after one retry",
			succeedAt: 2,
			wantTimes: []time.Duration{0, time.Second},
		},
		{
			name:      "retries exhausted",
			wantTimes: []time.Duration{0, time.Second, 4 * time.Second, 9 * time.Second},
			wantErr:   last,
		},
		{
			name:      "permanent error",
			permanent: true,
			wantTimes: []time.Duration{0},
			wantErr:   transient,
		},
		{
			name:      "deadline interrupts wait",
			deadline:  1500 * time.Millisecond,
			wantTimes: []time.Duration{0, time.Second},
			wantErr:   context.DeadlineExceeded,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := t.Context()
				if tt.deadline > 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, tt.deadline)
					defer cancel()
				}

				start := time.Now()
				var times []time.Duration

				err := Do(ctx, func() (bool, error) {
					times = append(times, time.Since(start))
					switch len(times) {
					case tt.succeedAt:
						return false, nil
					case 4:
						return true, last
					default:
						return !tt.permanent, transient
					}
				})

				require.ErrorIs(t, err, tt.wantErr)
				require.Equal(t, tt.wantTimes, times)
				if tt.deadline > 0 {
					require.Equal(t, tt.deadline, time.Since(start))
				}
			})
		})
	}
}

func TestDoWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := Do(ctx, func() (bool, error) {
		t.Fatal("attempt started after cancellation")
		return false, nil
	})

	require.ErrorIs(t, err, context.Canceled)
}
