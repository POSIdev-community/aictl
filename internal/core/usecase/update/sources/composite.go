package sources

import (
	"context"

	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

type sourcesUseCase interface {
	Execute(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string) error
}

type languagesUseCase interface {
	Execute(ctx context.Context) error
}

// Composite uploads sources and optionally updates project languages in one command.
type Composite struct {
	sources   sourcesUseCase
	languages languagesUseCase
}

func NewComposite(sources sourcesUseCase, languages languagesUseCase) (*Composite, error) {
	if sources == nil {
		return nil, validation.NewRequiredError("sources")
	}
	if languages == nil {
		return nil, validation.NewRequiredError("languages")
	}

	return &Composite{sources: sources, languages: languages}, nil
}

func (c *Composite) Execute(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string, updateLanguages bool) error {
	if err := c.sources.Execute(ctx, sourcePath, filters, tempDir); err != nil {
		return err
	}

	if updateLanguages {
		if err := c.languages.Execute(ctx); err != nil {
			return err
		}
	}

	return nil
}
