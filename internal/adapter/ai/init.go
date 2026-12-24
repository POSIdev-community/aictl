package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v5_x"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_0"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_1"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_3"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_4"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_5"
	"github.com/POSIdev-community/aictl/internal/core/domain/version"
	"github.com/POSIdev-community/aictl/pkg/logger"
)

// sessionScopedSignoutMin is the first AIE version whose /api/auth/signout closes only the current JWT.
// On earlier servers signout invalidates every session issued for the access token.
var sessionScopedSignoutMin, _ = version.NewVersion("6.3.0")

type versionGetter interface {
	GetVersion(ctx context.Context) (version.Version, error)
}

var clientInitializers = []common.Initializer{
	v6_5.Initializer,
	v6_4.Initializer,
	v6_3.Initializer,
	v6_1.Initializer,
	v6_0.Initializer,
	v5_x.Initializer,
}

func (a *Adapter) Initialize(ctx context.Context) error {
	a.cachedLicense = nil
	a.activeClient = nil

	probeClient, probeInit, serverVersion, err := a.probeServerVersion(ctx)
	if err != nil {
		return err
	}

	target := initializerForVersion(serverVersion)
	if target == nil {
		a.discardClient(ctx, probeClient, serverVersion, true)

		return fmt.Errorf("initialize ai client: unsupported server version %s", serverVersion)
	}

	client := probeClient
	if !probeInit.Matches(serverVersion) {
		a.discardClient(ctx, probeClient, serverVersion, true)

		client, err = target.Connect(ctx, a.baseClient, a.cfg)
		if err != nil {
			a.discardClient(ctx, client, serverVersion, true)

			return fmt.Errorf("initialize ai client: %w", err)
		}
	}

	a.serverVersion = serverVersion
	a.activeClient = client

	lic, licErr := a.activeClient.CheckLicense(ctx)
	if licErr != nil {
		return licErr
	}
	a.cachedLicense = lic

	return nil
}

func (a *Adapter) probeServerVersion(ctx context.Context) (ClientAi, common.Initializer, version.Version, error) {
	var probeErrs []error

	for _, init := range clientInitializers {
		client, ver, err := init.ProbeVersion(ctx, a.baseClient, a.cfg)
		if err == nil {
			return client, init, ver, nil
		}

		probeErrs = append(probeErrs, err)
		a.discardClient(ctx, client, version.Version{}, false)
	}

	if len(probeErrs) > 0 {
		return nil, nil, version.Version{}, fmt.Errorf("initialize ai client: no compatible client found: %w", errors.Join(probeErrs...))
	}

	return nil, nil, version.Version{}, fmt.Errorf("initialize ai client: no compatible client found")
}

func initializerForVersion(ver version.Version) common.Initializer {
	for _, init := range clientInitializers {
		if init.Matches(ver) {
			return init
		}
	}

	return nil
}

func signoutInvalidatesAllSessions(ver version.Version) bool {
	if ver.Major == 0 {
		return false
	}

	return ver.Less(sessionScopedSignoutMin)
}

// discardClient closes a client that will not be used for the rest of the command.
// On AIE < 6.3 Signout would also kill the session we are about to open, so only Reset locally.
func (a *Adapter) discardClient(ctx context.Context, client ClientAi, serverVersion version.Version, versionKnown bool) {
	if client != nil && (!versionKnown || !signoutInvalidatesAllSessions(serverVersion)) {
		a.signOutCandidate(ctx, client)
	}

	a.baseClient.Reset()
}

func (a *Adapter) waitUntilNewSessionStable(ctx context.Context) error {
	init := initializerForVersion(a.serverVersion)
	if init == nil {
		return nil
	}

	waitCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), common.GlobalSignoutSettleTimeout)
	defer cancel()

	var lastErr error
	for {
		if err := waitCtx.Err(); err != nil {
			if lastErr != nil {
				return fmt.Errorf("wait for signout settle: %w", lastErr)
			}

			return fmt.Errorf("wait for signout settle: %w", err)
		}

		client, err := init.Connect(waitCtx, a.baseClient, a.cfg)
		if err == nil {
			err = confirmSessionAlive(waitCtx, client)
		}
		a.baseClient.Reset()
		if err == nil {
			return nil
		}

		lastErr = err
		timer := time.NewTimer(common.GlobalSignoutSettleInterval)
		select {
		case <-waitCtx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
}

func confirmSessionAlive(ctx context.Context, client ClientAi) error {
	getter, ok := client.(versionGetter)
	if !ok {
		_, err := client.CheckLicense(ctx)

		return err
	}

	if _, err := getter.GetVersion(ctx); err != nil {
		return err
	}

	timer := time.NewTimer(common.GlobalSignoutConfirmDelay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}

	_, err := getter.GetVersion(ctx)

	return err
}

func logSignoutSettle(ctx context.Context, err error) {
	if err == nil {
		return
	}

	log := logger.FromContext(ctx)
	log.Debugf("signout settle: %v", err)
	log.FileError(fmt.Sprintf("signout settle: %v", err))
}
