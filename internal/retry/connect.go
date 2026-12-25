package retry

import (
	"context"
	"errors"
	"net"
	"syscall"
)

func DialError(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}

	if dns, ok := errors.AsType[*net.DNSError](err); ok {
		return !dns.IsNotFound && (dns.IsTemporary || dns.IsTimeout)
	}

	var op *net.OpError
	if !errors.As(err, &op) {
		return false
	}

	if op.Op == "proxyconnect" && !errors.As(op.Err, &op) {
		return false
	}

	if op.Op != "dial" {
		return false
	}

	return op.Timeout() ||
		errors.Is(op, syscall.ECONNREFUSED) ||
		errors.Is(op, syscall.ECONNRESET) ||
		errors.Is(op, syscall.ENETUNREACH) ||
		errors.Is(op, syscall.EHOSTUNREACH)
}
