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
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	"github.com/elastic/go-elasticsearch/v9"
)

type unreadableBody struct{ *strings.Reader }

func (unreadableBody) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestBulkIndexerUnreadableBodyIsNotSent(t *testing.T) {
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

	for _, item := range []BulkIndexerItem{
		{Action: "index", DocumentID: "bad", Body: unreadableBody{strings.NewReader(`{}`)}},
		{Action: "index", DocumentID: "good", Body: strings.NewReader(`{}`)},
	} {
		if err := bi.Add(context.Background(), item); err != nil {
			t.Fatal(err)
		}
	}
	if err := bi.Close(context.Background()); err != nil {
		t.Fatal(err)
	}

	if want := `{"index":{"_id":"good"}}` + "\n{}\n"; sent != want {
		t.Errorf("sent %q, want %q", sent, want)
	}
}
