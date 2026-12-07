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

// Metadata about an inference endpoint, such as the model it serves, where it
// is available and what it supports. It is returned for the endpoints of the
// Elastic Inference Service. The internal fields that Elasticsearch uses to
// track the metadata are not part of the response.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/inference/_types/EndpointMetadata.ts#L23-L61
type EndpointMetadata struct {
	// Capabilities The capabilities of the endpoint.
	Capabilities *EndpointMetadataCapabilities `json:"capabilities,omitempty"`
	// DeniedByRegionPolicy If `true`, the region policy of the caller prohibits access to the endpoint.
	DeniedByRegionPolicy *bool `json:"denied_by_region_policy,omitempty"`
	// Display Information to display for the endpoint.
	Display EndpointMetadataDisplay `json:"display"`
	// Heuristics Properties of the endpoint that help clients to determine which model to use.
	Heuristics EndpointMetadataHeuristics `json:"heuristics"`
	// ModelIdentity The identity of the model that the endpoint serves.
	ModelIdentity *EndpointMetadataModelIdentity `json:"model_identity,omitempty"`
	// Regions The regions in which the endpoint is available.
	Regions []EndpointMetadataRegion `json:"regions,omitempty"`
}

func (s *EndpointMetadata) UnmarshalJSON(data []byte) error {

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

		case "capabilities":
			if err := dec.Decode(&s.Capabilities); err != nil {
				return fmt.Errorf("%s | %w", "Capabilities", err)
			}

		case "denied_by_region_policy":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "DeniedByRegionPolicy", err)
				}
				s.DeniedByRegionPolicy = &value
			case bool:
				s.DeniedByRegionPolicy = &v
			}

		case "display":
			if err := dec.Decode(&s.Display); err != nil {
				return fmt.Errorf("%s | %w", "Display", err)
			}

		case "heuristics":
			if err := dec.Decode(&s.Heuristics); err != nil {
				return fmt.Errorf("%s | %w", "Heuristics", err)
			}

		case "model_identity":
			if err := dec.Decode(&s.ModelIdentity); err != nil {
				return fmt.Errorf("%s | %w", "ModelIdentity", err)
			}

		case "regions":
			if err := dec.Decode(&s.Regions); err != nil {
				return fmt.Errorf("%s | %w", "Regions", err)
			}

		}
	}
	return nil
}

// NewEndpointMetadata returns a EndpointMetadata.
func NewEndpointMetadata() *EndpointMetadata {
	r := &EndpointMetadata{}

	return r
}
