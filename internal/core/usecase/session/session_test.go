package session

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeAI struct {
	initErr    error
	signoutErr error
	initCalls  int
	signouts   int
}

func (f *fakeAI) InitializeWithRetry(context.Context) error {
	f.initCalls++
	return f.initErr
}

func (f *fakeAI) Signout(context.Context) error {
	f.signouts++
	return f.signoutErr
}

func TestDo_SignsOutAfterSuccess(t *testing.T) {
	t.Parallel()

	ai := &fakeAI{}
	err := Do(t.Context(), ai, func() error { return nil })
	require.NoError(t, err)
	require.Equal(t, 1, ai.initCalls)
	require.Equal(t, 1, ai.signouts)
}

func TestDo_SignsOutAfterUseCaseError(t *testing.T) {
	t.Parallel()

	ai := &fakeAI{}
	want := errors.New("usecase failed")
	err := Do(t.Context(), ai, func() error { return want })
	require.ErrorIs(t, err, want)
	require.Equal(t, 1, ai.initCalls)
	require.Equal(t, 1, ai.signouts)
}

func TestDo_SignoutErrorIsIgnored(t *testing.T) {
	t.Parallel()

	ai := &fakeAI{signoutErr: errors.New("signout failed")}
	err := Do(t.Context(), ai, func() error { return nil })
	require.NoError(t, err)
	require.Equal(t, 1, ai.signouts)
}

func TestDo_InitializeErrorSkipsUseCaseAndSignsOut(t *testing.T) {
	t.Parallel()

	ai := &fakeAI{initErr: errors.New("auth failed")}
	called := false
	err := Do(t.Context(), ai, func() error {
		called = true
		return nil
	})
	require.ErrorContains(t, err, "initialize with retry")
	require.False(t, called)
	require.Equal(t, 1, ai.signouts)
}

func TestWrap0_RunsSessionAroundInner(t *testing.T) {
	t.Parallel()

	ai := &fakeAI{}
	inner := &fakeExec0{}
	wrapped := Wrap0(ai, inner)
	require.NoError(t, wrapped.Execute(t.Context()))
	require.Equal(t, 1, inner.calls)
	require.Equal(t, 1, ai.initCalls)
	require.Equal(t, 1, ai.signouts)
}

type fakeExec0 struct {
	calls int
}

func (f *fakeExec0) Execute(context.Context) error {
	f.calls++
	return nil
}
