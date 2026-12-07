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

// BitmapTermsQuery type.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/_types/query_dsl/BitmapTermsQuery.ts#L23-L38
type BitmapTermsQuery struct {
	// Boost Floating point number used to decrease or increase the relevance scores of
	// the query. Boost values are relative to the default value of 1.0. A boost
	// value between 0 and 1.0 decreases the relevance score. A value greater than
	// 1.0 increases the relevance score.
	Boost *float32 `json:"boost,omitempty"`
	// Field The name of the field to search against. It must be an `integer` or a `long`
	// field with `index` enabled.
	Field      string  `json:"field"`
	QueryName_ *string `json:"_name,omitempty"`
	// Value The values to match, as a base64-encoded serialized roaring bitmap in
	// little-endian byte order. The type of the field determines the expected
	// format: an `integer` field expects a 32-bit roaring bitmap, and a `long`
	// field expects a 64-bit roaring bitmap in the portable format. The bitmap can
	// only contain non-negative values: from `0` to `2^31 - 1` for an `integer`
	// field and from `0` to `2^63 - 1` for a `long` field.
	Value string `json:"value"`
}

func (s *BitmapTermsQuery) UnmarshalJSON(data []byte) error {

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

		case "boost":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseFloat(v, 32)
				if err != nil {
					return fmt.Errorf("%s | %w", "Boost", err)
				}
				f := float32(value)
				s.Boost = &f
			case float64:
				f := float32(v)
				s.Boost = &f
			}

		case "field":
			if err := dec.Decode(&s.Field); err != nil {
				return fmt.Errorf("%s | %w", "Field", err)
			}

		case "_name":
			var tmp json.RawMessage
			if err := dec.Decode(&tmp); err != nil {
				return fmt.Errorf("%s | %w", "QueryName_", err)
			}
			o := string(tmp[:])
			o, err = strconv.Unquote(o)
			if err != nil {
				o = string(tmp[:])
			}
			s.QueryName_ = &o

		case "value":
			var tmp json.RawMessage
			if err := dec.Decode(&tmp); err != nil {
				return fmt.Errorf("%s | %w", "Value", err)
			}
			o := string(tmp[:])
			o, err = strconv.Unquote(o)
			if err != nil {
				o = string(tmp[:])
			}
			s.Value = o

		}
	}
	return nil
}

// NewBitmapTermsQuery returns a BitmapTermsQuery.
func NewBitmapTermsQuery() *BitmapTermsQuery {
	r := &BitmapTermsQuery{}

	return r
}

type BitmapTermsQueryVariant interface {
	BitmapTermsQueryCaster() *BitmapTermsQuery
}

func (s *BitmapTermsQuery) BitmapTermsQueryCaster() *BitmapTermsQuery {
	return s
}
