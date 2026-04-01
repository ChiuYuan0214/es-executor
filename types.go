package esexecutor

import "context"

type Ordering int

const (
	Ascending Ordering = iota
	Descending
)

type Indexable interface {
	IndexName() string
	DocID() string
}

type SearchDB interface {
	Index(ctx context.Context, doc Indexable) (err error)
	NewSearch() *SearchExecutor
}
