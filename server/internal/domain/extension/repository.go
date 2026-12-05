package extension

import "context"

// Repository persists extension sources and installed extension records.
type Repository interface {
	ListSources(ctx context.Context) ([]*Source, error)
	GetSourceByID(ctx context.Context, id int64) (*Source, error)
	CreateSource(ctx context.Context, src *Source) error
	UpdateSource(ctx context.Context, src *Source) error
	DeleteSource(ctx context.Context, id int64) error

	ListExtensions(ctx context.Context) ([]*Extension, error)
	ListExtensionsBySourceID(ctx context.Context, sourceID int64) ([]*Extension, error)
	GetExtensionByID(ctx context.Context, id int64) (*Extension, error)
	GetExtensionByExtID(ctx context.Context, extID string) (*Extension, error)
	CreateExtension(ctx context.Context, ext *Extension) error
	UpdateExtension(ctx context.Context, ext *Extension) error
	DeleteExtension(ctx context.Context, id int64) error
}
