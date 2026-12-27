// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

//go:build !integration

package esutil

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	"github.com/elastic/go-elasticsearch/v9"
)

func TestBulkIndexerAddItemAgain(t *testing.T) {
	var sent string
	client, err := elasticsearch.NewBase(elasticsearch.WithTransportOptions(elastictransport.WithTransport(
		&mockTransport{RoundTripFunc: func(req *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(req.Body)
			sent += string(b)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Elastic-Product": []string{"Elasticsearch"}},
				Body:       io.NopCloser(strings.NewReader(`{"items":[{"index":{"status":201}}]}`)),
			}, nil
		}})))
	if err != nil {
		t.Fatal(err)
	}
	bi, err := NewBulkIndexer(BulkIndexerConfig{Client: client, NumWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}

	var added BulkIndexerItem
	err = bi.Add(context.Background(), BulkIndexerItem{
		Action:     "index",
		DocumentID: "1",
		Body:       strings.NewReader(`{}`),
		OnSuccess: func(_ context.Context, item BulkIndexerItem, _ BulkIndexerResponseItem) {
			added = item
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bi.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	sent = ""
	added.OnSuccess = nil
	if err := bi.Add(context.Background(), added); err != nil {
		t.Fatal(err)
	}
	if err := bi.Close(context.Background()); err != nil {
		t.Fatal(err)
	}

	if want := `{"index":{"_id":"1"}}` + "\n{}\n"; sent != want {
		t.Errorf("sent %q, want %q", sent, want)
	}
}
