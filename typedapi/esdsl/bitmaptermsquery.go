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

package esdsl

import "github.com/elastic/go-elasticsearch/v9/typedapi/types"

type _bitmapTermsQuery struct {
	v *types.BitmapTermsQuery
}

// Returns documents whose `integer` or `long` field value is contained in a
// roaring bitmap that is provided as a base64-encoded string. It is the
// counterpart of the `terms` query for very large sets of numeric values.
func NewBitmapTermsQuery(value string) *_bitmapTermsQuery {

	tmp := &_bitmapTermsQuery{v: types.NewBitmapTermsQuery()}

	tmp.Value(value)

	return tmp

}

func (s *_bitmapTermsQuery) Field(field string) *_bitmapTermsQuery {

	s.v.Field = field

	return s
}

func (s *_bitmapTermsQuery) Value(value string) *_bitmapTermsQuery {

	s.v.Value = value

	return s
}

func (s *_bitmapTermsQuery) Boost(boost float32) *_bitmapTermsQuery {

	s.v.Boost = &boost

	return s
}

func (s *_bitmapTermsQuery) QueryName_(queryname_ string) *_bitmapTermsQuery {

	s.v.QueryName_ = &queryname_

	return s
}

func (s *_bitmapTermsQuery) QueryCaster() *types.Query {
	container := types.NewQuery()

	container.BitmapTerms = s.v

	return container
}

func (s *_bitmapTermsQuery) BitmapTermsQueryCaster() *types.BitmapTermsQuery {
	return s.v
}
