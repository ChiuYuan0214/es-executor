package esexecutor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/ChiuYuan0214/depin"
	"github.com/elastic/go-elasticsearch/v8"
)

var (
	endpoint = "your-endpoint"
	username = "your-username"
	password = "your-password"
)

var _ SearchDB = (*ElasticSearch)(nil)
var _ depin.Runnable = (*ElasticSearch)(nil)

type ElasticSearch struct {
	client *elasticsearch.Client
}

func (i *ElasticSearch) Run() (err error) {
	cfg := elasticsearch.Config{
		Addresses: []string{
			endpoint,
		},
		Username: username,
		Password: password,
	}

	i.client, err = elasticsearch.NewClient(cfg)
	if err != nil {
		err = fmt.Errorf("error creating the client: %w", err)
		return
	}

	res, err := i.client.Info()
	if err != nil {
		err = fmt.Errorf("error getting response: %s", err)
		return
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != 200 {
		data, rErr := io.ReadAll(res.Body)
		if rErr != nil {
			err = errors.New("failed to connect to elasticsearch")
			return
		}
		err = errors.New(string(data))
		return
	}

	return
}

func (i *ElasticSearch) Stop() {
}

func (i *ElasticSearch) Index(ctx context.Context, doc Indexable) (err error) {
	var buf bytes.Buffer
	err = json.NewEncoder(&buf).Encode(doc)
	if err != nil {
		err = fmt.Errorf("error encoding document: %s", err)
		return
	}

	res, err := i.client.Index(
		doc.IndexName(),
		&buf,
		i.client.Index.WithDocumentID(doc.DocID()),
		i.client.Index.WithContext(ctx),
	)
	if err != nil {
		err = fmt.Errorf("error indexing document: %s", err)
		return
	}
	defer func() { _ = res.Body.Close() }()
	log.Println(res)

	return
}

func (i *ElasticSearch) NewSearch() *SearchExecutor {
	return &SearchExecutor{
		client: i.client,
	}
}
