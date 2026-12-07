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

	"github.com/elastic/go-elasticsearch/v9/typedapi/types/enums/endpointmetadatastatus"
)

// EndpointMetadataHeuristics type.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/inference/_types/EndpointMetadata.ts#L70-L87
type EndpointMetadataHeuristics struct {
	// EndOfLifeDate The date on which the model reaches the end of its life, in `yyyy-MM-dd`
	// format.
	EndOfLifeDate *string `json:"end_of_life_date,omitempty"`
	// Properties Tags that describe the properties of the model, for example `multilingual`,
	// `english` or `multimodal`.
	Properties []string `json:"properties"`
	// ReleaseDate The date on which the model was released, in `yyyy-MM-dd` format.
	ReleaseDate *string `json:"release_date,omitempty"`
	// Status The release status of the model.
	Status *endpointmetadatastatus.EndpointMetadataStatus `json:"status,omitempty"`
}

func (s *EndpointMetadataHeuristics) UnmarshalJSON(data []byte) error {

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

		case "end_of_life_date":
			var tmp json.RawMessage
			if err := dec.Decode(&tmp); err != nil {
				return fmt.Errorf("%s | %w", "EndOfLifeDate", err)
			}
			o := string(tmp[:])
			o, err = strconv.Unquote(o)
			if err != nil {
				o = string(tmp[:])
			}
			s.EndOfLifeDate = &o

		case "properties":
			if err := dec.Decode(&s.Properties); err != nil {
				return fmt.Errorf("%s | %w", "Properties", err)
			}

		case "release_date":
			var tmp json.RawMessage
			if err := dec.Decode(&tmp); err != nil {
				return fmt.Errorf("%s | %w", "ReleaseDate", err)
			}
			o := string(tmp[:])
			o, err = strconv.Unquote(o)
			if err != nil {
				o = string(tmp[:])
			}
			s.ReleaseDate = &o

		case "status":
			if err := dec.Decode(&s.Status); err != nil {
				return fmt.Errorf("%s | %w", "Status", err)
			}

		}
	}
	return nil
}

// NewEndpointMetadataHeuristics returns a EndpointMetadataHeuristics.
func NewEndpointMetadataHeuristics() *EndpointMetadataHeuristics {
	r := &EndpointMetadataHeuristics{}

	return r
}
