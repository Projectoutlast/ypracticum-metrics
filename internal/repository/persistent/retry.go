package persistent

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/Projectoutlast/ypracticum-metrics/internal/retry"
	"github.com/jackc/pgx/v5/pgconn"
)

const operationTimeout = 12 * time.Second

func Retry(ctx context.Context, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	f := func() (bool, error) {
		err := fn(ctx)

		return connectionError(err), err
	}

	return retry.Do(ctx, f)
}

func connectionError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return len(pgErr.Code) == 5 && strings.HasPrefix(pgErr.Code, "08")
	}

	if retry.DialError(err) ||
		errors.Is(err, pgconn.ErrConnClosed) ||
		errors.Is(err, net.ErrClosed) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	var op *net.OpError

	return errors.As(err, &op) &&
		(op.Op == "read" || op.Op == "write") &&
		(op.Timeout() || errors.Is(op, syscall.ECONNRESET) || errors.Is(op, syscall.EPIPE))

}
