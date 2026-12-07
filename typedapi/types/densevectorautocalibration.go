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

// DenseVectorAutoCalibration holds the union for the following types:
//
//	OsqDenseVectorAutoCalibration
//
// The auto-calibration information of a `dense_vector` field, aggregated over
// the segments that share the same parameters.
//
// The shape of `parameters` depends on the quantization method of the field.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/cluster/stats/types.ts#L233-L240
type DenseVectorAutoCalibration any
