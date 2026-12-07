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

type _updateOperation struct {
	v *types.UpdateOperation
}

// Perform a partial document update. The following line must contain the
// partial document and update options.
func NewUpdateOperation() *_updateOperation {

	return &_updateOperation{v: types.NewUpdateOperation()}

}

func (s *_updateOperation) ListExecutedPipelines(listexecutedpipelines bool) *_updateOperation {

	s.v.ListExecutedPipelines = &listexecutedpipelines

	return s
}

func (s *_updateOperation) Pipeline(pipeline string) *_updateOperation {

	s.v.Pipeline = &pipeline

	return s
}

func (s *_updateOperation) RequireAlias(requirealias bool) *_updateOperation {

	s.v.RequireAlias = &requirealias

	return s
}

func (s *_updateOperation) RetryOnConflict(retryonconflict int) *_updateOperation {

	s.v.RetryOnConflict = &retryonconflict

	return s
}

func (s *_updateOperation) Source_(sourceconfig types.SourceConfigVariant) *_updateOperation {

	s.v.Source_ = *sourceconfig.SourceConfigCaster()

	return s
}

func (s *_updateOperation) Id_(id string) *_updateOperation {

	s.v.Id_ = &id

	return s
}

func (s *_updateOperation) IfPrimaryTerm(ifprimaryterm int64) *_updateOperation {

	s.v.IfPrimaryTerm = &ifprimaryterm

	return s
}

func (s *_updateOperation) IfSeqNo(sequencenumber int64) *_updateOperation {

	s.v.IfSeqNo = &sequencenumber

	return s
}

func (s *_updateOperation) Index_(indexname string) *_updateOperation {

	s.v.Index_ = &indexname

	return s
}

func (s *_updateOperation) RouteSlice(sliceid string) *_updateOperation {

	s.v.RouteSlice = &sliceid

	return s
}

func (s *_updateOperation) Routing(routing string) *_updateOperation {

	s.v.Routing = &routing

	return s
}

func (s *_updateOperation) OperationContainerCaster() *types.OperationContainer {
	container := types.NewOperationContainer()

	container.Update = s.v

	return container
}

func (s *_updateOperation) UpdateOperationCaster() *types.UpdateOperation {
	return s.v
}
