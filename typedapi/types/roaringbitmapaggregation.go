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

// Code generated from the elasticsearch-specification DO NOT EDIT.
// https://github.com/elastic/elasticsearch-specification/tree/58201ec7f305e8089b99af3c56bcd7fc7474fea6

package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// RoaringBitmapAggregation type.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/_types/aggregations/metric.ts#L266-L278
type RoaringBitmapAggregation struct {
	// Field The `integer` or `long` field from which to collect the distinct values.
	// Scripts are not supported, so the field must be mapped.
	Field string `json:"field"`
	// Missing The value to use for documents that do not have a value for the field. It
	// must be non-negative and fit the `integer` or `long` type of the field. By
	// default, documents without a value are ignored.
	Missing *int64 `json:"missing,omitempty"`
}

func (s *RoaringBitmapAggregation) UnmarshalJSON(data []byte) error {

	dec := json.NewDecoder(bytes.NewReader(data))

	for {
		t, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}

		switch t {

		case "field":
			if err := dec.Decode(&s.Field); err != nil {
				return fmt.Errorf("%s | %w", "Field", err)
			}

		case "missing":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return fmt.Errorf("%s | %w", "Missing", err)
				}
				s.Missing = &value
			case float64:
				f := int64(v)
				s.Missing = &f
			}

		}
	}
	return nil
}

// NewRoaringBitmapAggregation returns a RoaringBitmapAggregation.
func NewRoaringBitmapAggregation() *RoaringBitmapAggregation {
	r := &RoaringBitmapAggregation{}

	return r
}

type RoaringBitmapAggregationVariant interface {
	RoaringBitmapAggregationCaster() *RoaringBitmapAggregation
}

func (s *RoaringBitmapAggregation) RoaringBitmapAggregationCaster() *RoaringBitmapAggregation {
	return s
}
