package common

import (
	"context"
	"time"
)

// SignoutTimeout is the deadline for closing an AIE session after the command context is done.
const SignoutTimeout = 10 * time.Second

// GlobalSignoutSettleTimeout is how long to wait until AIE < 6.3 finishes invalidating sessions.
const GlobalSignoutSettleTimeout = 10 * time.Second

// GlobalSignoutSettleInterval is the poll interval while waiting for a new JWT to stay valid.
const GlobalSignoutSettleInterval = 100 * time.Millisecond

// GlobalSignoutConfirmDelay is the pause between two version checks that prove a JWT survived.
const GlobalSignoutConfirmDelay = 150 * time.Millisecond

// SignoutContext returns a context that survives caller cancellation so logout can still run.
func SignoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), SignoutTimeout)
}
