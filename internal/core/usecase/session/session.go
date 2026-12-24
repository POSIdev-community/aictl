package session

import (
	"context"
	"fmt"

	"github.com/POSIdev-community/aictl/pkg/logger"
)

// AISession opens and closes an AIE JWT session around a usecase call.
type AISession interface {
	InitializeWithRetry(ctx context.Context) error
	Signout(ctx context.Context) error
}

// Do initializes the AI session, runs next, then signs out.
// Signout errors are logged and do not replace the usecase result.
func Do(ctx context.Context, ai AISession, next func() error) error {
	defer signOut(ctx, ai)

	if err := ai.InitializeWithRetry(ctx); err != nil {
		return fmt.Errorf("initialize with retry: %w", err)
	}

	return next()
}

func signOut(ctx context.Context, ai AISession) {
	if err := ai.Signout(ctx); err != nil {
		log := logger.FromContext(ctx)
		log.Debugf("signout: %v", err)
		log.FileError(fmt.Sprintf("signout: %v", err))
	}
}
