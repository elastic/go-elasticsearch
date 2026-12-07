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

type _sparseVectorIndexOptions struct {
	v *types.SparseVectorIndexOptions
}

func NewSparseVectorIndexOptions() *_sparseVectorIndexOptions {

	return &_sparseVectorIndexOptions{v: types.NewSparseVectorIndexOptions()}

}

func (s *_sparseVectorIndexOptions) Prune(prune bool) *_sparseVectorIndexOptions {

	s.v.Prune = &prune

	return s
}

func (s *_sparseVectorIndexOptions) PruningConfig(pruningconfig types.TokenPruningConfigVariant) *_sparseVectorIndexOptions {

	s.v.PruningConfig = pruningconfig.TokenPruningConfigCaster()

	return s
}

func (s *_sparseVectorIndexOptions) SemanticTextIndexOptionsCaster() *types.SemanticTextIndexOptions {
	container := types.NewSemanticTextIndexOptions()

	container.SparseVector = s.v

	return container
}

func (s *_sparseVectorIndexOptions) SparseVectorIndexOptionsCaster() *types.SparseVectorIndexOptions {
	return s.v
}
