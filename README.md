# es-executor

A Go library that wraps the [Elasticsearch Go client](https://github.com/elastic/go-elasticsearch) with a fluent, chainable query builder. It reduces boilerplate when performing common search operations against Elasticsearch 8.x.

## Installation

```bash
go get github.com/ChiuYuan0214/es-executor
```

## Setup

`ElasticSearch` implements the `depin.Runnable` interface, so it can be wired into a dependency injection container. To initialize it manually, set your credentials in `es.go` and call `Run()`:

```go
es := &esexecutor.ElasticSearch{}
if err := es.Run(); err != nil {
    log.Fatal(err)
}
```

> **Note:** The default `endpoint`, `username`, and `password` variables in `es.go` should be replaced with your actual Elasticsearch credentials before use.

## Indexing a Document

Implement the `Indexable` interface on your struct:

```go
type Article struct {
    ID    string `json:"id"`
    Title string `json:"title"`
    Body  string `json:"body"`
}

func (a *Article) IndexName() string { return "articles" }
func (a *Article) DocID() string     { return a.ID }
```

Then index a document:

```go
doc := &Article{ID: "1", Title: "Hello", Body: "World"}
if err := es.Index(ctx, doc); err != nil {
    log.Fatal(err)
}
```

## Searching

Call `NewSearch()` to get a `SearchExecutor`, chain your query conditions, then call `Scan` or `Count`.

### Basic match query

```go
var result map[string]any
err := es.NewSearch().
    Index("articles").
    MustMatch("title", "Hello").
    Size(10).
    Scan(ctx, &result)
```

### Match phrase

```go
err := es.NewSearch().
    Index("articles").
    MustMatchPhrase("body", "quick brown fox").
    Scan(ctx, &result)
```

### Filter by multiple terms

```go
err := es.NewSearch().
    Index("articles").
    MustTerms("status", []string{"published", "featured"}).
    Scan(ctx, &result)
```

### Range filter

```go
// Greater than
err := es.NewSearch().
    Index("articles").
    MustMatch("category", "news").
    MustGreaterThan("published_at", "2024-01-01").
    Scan(ctx, &result)

// Less than
err := es.NewSearch().
    Index("logs").
    MustTerms("level", []string{"error"}).
    MustLessThan("timestamp", "2024-12-31").
    Scan(ctx, &result)
```

### Sorting

```go
err := es.NewSearch().
    Index("articles").
    MustMatch("category", "news").
    Sort("published_at", esexecutor.Descending).
    Size(20).
    Scan(ctx, &result)
```

### Count

```go
count, err := es.NewSearch().
    Index("articles").
    MustMatch("title", "Hello").
    Count(ctx)
```

### Aggregation

```go
var result map[string]any
err := es.NewSearch().
    Index("articles").
    MustMatch("status", "published").
    Agg("author_id", "article_id").
    AggSize(10).
    AggSort("target_count", esexecutor.Descending).
    Scan(ctx, &result)
```

`Agg(aggField, countField)` groups by `aggField` and counts occurrences of `countField` within each bucket.

## API Reference

### `ElasticSearch`

| Method | Description |
|--------|-------------|
| `Run() error` | Initializes the Elasticsearch client and verifies connectivity |
| `Stop()` | No-op, satisfies the `depin.Runnable` interface |
| `Index(ctx, doc) error` | Indexes a document that implements `Indexable` |
| `NewSearch() *SearchExecutor` | Returns a new query builder |

### `SearchExecutor` (chainable)

| Method | Description |
|--------|-------------|
| `Index(name)` | Sets the target index |
| `MustMatch(field, value)` | Full-text match on a field |
| `MustMatchPhrase(field, value)` | Exact phrase match on a field |
| `MustTerms(field, value)` | Filter by a list of exact terms |
| `MustGreaterThan(field, value)` | Range filter: field > value |
| `MustLessThan(field, value)` | Range filter: field < value |
| `Sort(field, ordering)` | Sort results (`Ascending` / `Descending`) |
| `Size(n)` | Limit number of results returned |
| `Agg(aggField, countField)` | Bucket aggregation with value count |
| `AggSize(n)` | Limit number of aggregation buckets |
| `AggSort(field, ordering)` | Sort aggregation buckets |
| `Scan(ctx, container)` | Execute search and decode response into container |
| `Count(ctx)` | Execute count query and return the count |

## License

MIT
