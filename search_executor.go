package esexecutor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
)

type KeyVal struct {
	Key    string
	SubKey string
	Val    any
}

type SearchExecutor struct {
	indexName       string
	client          *elasticsearch.Client
	mustMatch       *KeyVal
	mustMatchPhrase *KeyVal
	mustTerms       []KeyVal
	mustRange       *KeyVal
	sort            *KeyVal
	size            *int64
	aggField        *KeyVal
	aggSize         *int64
	aggSort         *KeyVal
}

func (s *SearchExecutor) Index(indexName string) *SearchExecutor {
	s.indexName = indexName
	return s
}

func (s *SearchExecutor) MustMatch(field string, match any) *SearchExecutor {
	s.mustMatch = &KeyVal{Key: field, Val: match}
	return s
}

func (s *SearchExecutor) MustMatchPhrase(field string, match any) *SearchExecutor {
	s.mustMatchPhrase = &KeyVal{Key: field, Val: match}
	return s
}

func (s *SearchExecutor) MustTerms(field string, match any) *SearchExecutor {
	s.mustTerms = append(s.mustTerms, KeyVal{Key: field, Val: match})
	return s
}

func (s *SearchExecutor) MustLessThan(field string, match any) *SearchExecutor {
	s.mustRange = &KeyVal{Key: field, SubKey: "lt", Val: match}
	return s
}

func (s *SearchExecutor) MustGreaterThan(field string, match any) *SearchExecutor {
	s.mustRange = &KeyVal{Key: field, SubKey: "gt", Val: match}
	return s
}

func (s *SearchExecutor) Sort(field string, ordering Ordering) *SearchExecutor {
	s.sort = &KeyVal{Key: field, Val: ordering}
	return s
}

func (s *SearchExecutor) Size(size int64) *SearchExecutor {
	s.size = &size
	return s
}

func (s *SearchExecutor) Agg(aggField, countField string) *SearchExecutor {
	s.aggField = &KeyVal{Key: aggField, Val: countField}
	return s
}

func (s *SearchExecutor) AggSize(size int64) *SearchExecutor {
	s.aggSize = &size
	return s
}

func (s *SearchExecutor) AggSort(sortField string, ordering Ordering) *SearchExecutor {
	s.aggSort = &KeyVal{Key: sortField, Val: ordering}
	return s
}

func (s *SearchExecutor) newQuery(forCount bool) (query map[string]any) {
	query = map[string]any{
		"query": map[string]any{
			"bool": map[string]any{
				"must": []map[string]any{},
			},
		},
	}

	q := map[string]any{}
	a := map[string]any{}
	b := map[string]any{}
	var m []map[string]any

	if s.mustMatch != nil {
		m = append(m, map[string]any{
			"match": map[string]any{
				s.mustMatch.Key: s.mustMatch.Val,
			}})
	}

	if s.mustMatchPhrase != nil {
		m = append(m, map[string]any{
			"match_phrase": map[string]any{
				s.mustMatchPhrase.Key: s.mustMatchPhrase.Val,
			}})
	}

	if s.mustTerms != nil {
		for _, t := range s.mustTerms {
			m = append(m, map[string]any{
				"terms": map[string]any{
					t.Key: t.Val,
				},
			})
		}
	}

	if forCount == false {
		if s.mustRange != nil {
			m = append(m, map[string]any{
				"range": map[string]any{
					s.mustRange.Key: map[string]any{
						s.mustRange.SubKey: s.mustRange.Val,
					},
				},
			})
		}

		if s.size != nil {
			query["size"] = *s.size
		}

		if s.sort != nil {
			order := "desc"
			ordering, ok := s.sort.Val.(Ordering)
			if ok && ordering == Ascending {
				order = "asc"
			}
			query["sort"] = map[string]any{
				s.sort.Key: map[string]any{
					"order": order,
				},
			}
		}
	}

	if s.aggField != nil {
		terms := map[string]any{
			"field": s.aggField.Key,
		}
		if s.aggSize != nil {
			terms["size"] = *s.aggSize
		}
		if s.aggSort != nil {
			order := "asc"
			if s.aggSort.Val == Descending {
				order = "desc"
			}
			terms["order"] = map[string]any{
				s.aggSort.Key: order,
			}
		}
		a["agg_key"] = map[string]any{
			"terms": terms,
			"aggs": map[string]any{
				"target_count": map[string]any{
					"value_count": map[string]any{
						"field": s.aggField.Val,
					},
				},
			},
		}
		a["total_count"] = map[string]any{
			"cardinality": map[string]any{
				"field": s.aggField.Key,
			},
		}
		query["aggs"] = a
	}

	b["must"] = m
	q["bool"] = b
	query["query"] = q

	//formattedJSON, _ := json.MarshalIndent(query, "", "  ")
	//fmt.Println("formattedJSON = ", string(formattedJSON))

	return
}

func (s *SearchExecutor) check() (err error) {
	if s.client == nil {
		err = errors.New("elasticsearch client is nil")
		return
	}
	if s.mustMatch == nil && s.mustMatchPhrase == nil && len(s.mustTerms) == 0 {
		err = errors.New("no args for search")
		return
	}
	return
}

func (s *SearchExecutor) Count(ctx context.Context) (count int64, err error) {
	if err = s.check(); err != nil {
		return
	}
	query := s.newQuery(true)

	var buf bytes.Buffer
	err = json.NewEncoder(&buf).Encode(query)
	if err != nil {
		err = fmt.Errorf("error encoding query: %s", err)
		return
	}

	res, err := s.client.Count(
		s.client.Count.WithContext(ctx),
		s.client.Count.WithIndex(s.indexName),
		s.client.Count.WithBody(&buf),
		s.client.Count.WithPretty(),
	)
	defer func() { _ = res.Body.Close() }()

	var result map[string]any
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		err = fmt.Errorf("error parsing the response body: %s", err)
		return
	}

	c, _ := result["count"].(float64)
	count = int64(c)

	return
}

func (s *SearchExecutor) Scan(ctx context.Context, container any) (err error) {
	if err = s.check(); err != nil {
		return
	}

	query := s.newQuery(false)

	var buf bytes.Buffer
	err = json.NewEncoder(&buf).Encode(query)
	if err != nil {
		err = fmt.Errorf("error encoding query: %s", err)
		return
	}

	res, err := s.client.Search(
		s.client.Search.WithContext(ctx),
		s.client.Search.WithIndex(s.indexName),
		s.client.Search.WithBody(&buf),
		s.client.Search.WithPretty(),
	)
	defer func() { _ = res.Body.Close() }()

	err = json.NewDecoder(res.Body).Decode(container)
	if err != nil {
		err = fmt.Errorf("error parsing the response body: %s", err)
		return
	}

	return
}
