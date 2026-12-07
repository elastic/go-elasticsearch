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

// Package endpointmetadatastatus
package endpointmetadatastatus

import "strings"

// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/inference/_types/EndpointMetadata.ts#L63-L68
type EndpointMetadataStatus struct {
	Name string
}

var (
	Beta = EndpointMetadataStatus{"beta"}

	Preview = EndpointMetadataStatus{"preview"}

	Ga = EndpointMetadataStatus{"ga"}

	Deprecated = EndpointMetadataStatus{"deprecated"}
)

func (e EndpointMetadataStatus) MarshalText() (text []byte, err error) {
	return []byte(e.String()), nil
}

func (e *EndpointMetadataStatus) UnmarshalText(text []byte) error {
	switch strings.ReplaceAll(strings.ToLower(string(text)), "\"", "") {

	case "beta":
		*e = Beta
	case "preview":
		*e = Preview
	case "ga":
		*e = Ga
	case "deprecated":
		*e = Deprecated
	default:
		*e = EndpointMetadataStatus{string(text)}
	}

	return nil
}

func (e EndpointMetadataStatus) String() string {
	return e.Name
}
