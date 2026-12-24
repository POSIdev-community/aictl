package sources

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

type fakeSources struct {
	calls int
	err   error
}

func (f *fakeSources) Execute(context.Context, string, gitignore.Filters, string) error {
	f.calls++
	return f.err
}

type fakeLanguages struct {
	calls int
	err   error
}

func (f *fakeLanguages) Execute(context.Context) error {
	f.calls++
	return f.err
}

func TestComposite_SourcesOnly(t *testing.T) {
	t.Parallel()

	src := &fakeSources{}
	lang := &fakeLanguages{}
	c, err := NewComposite(src, lang)
	require.NoError(t, err)

	require.NoError(t, c.Execute(t.Context(), "./src", gitignore.Filters{}, "", false))
	require.Equal(t, 1, src.calls)
	require.Equal(t, 0, lang.calls)
}

func TestComposite_SourcesThenLanguages(t *testing.T) {
	t.Parallel()

	src := &fakeSources{}
	lang := &fakeLanguages{}
	c, err := NewComposite(src, lang)
	require.NoError(t, err)

	require.NoError(t, c.Execute(t.Context(), "./src", gitignore.Filters{}, "", true))
	require.Equal(t, 1, src.calls)
	require.Equal(t, 1, lang.calls)
}

func TestComposite_SourcesErrorSkipsLanguages(t *testing.T) {
	t.Parallel()

	src := &fakeSources{err: errors.New("upload failed")}
	lang := &fakeLanguages{}
	c, err := NewComposite(src, lang)
	require.NoError(t, err)

	require.ErrorContains(t, c.Execute(t.Context(), "./src", gitignore.Filters{}, "", true), "upload failed")
	require.Equal(t, 1, src.calls)
	require.Equal(t, 0, lang.calls)
}
