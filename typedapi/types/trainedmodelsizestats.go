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
)

// TrainedModelSizeStats type.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/ml/_types/TrainedModel.ts#L150-L170
type TrainedModelSizeStats struct {
	// ModelSizeBytes The size of the model in bytes.
	ModelSizeBytes ByteSize `json:"model_size_bytes"`
	// PeakRuntimeNativeMemoryBytes The sum, across the nodes the deployment runs on, of the peak native memory
	// (resident set size) of each node's inference process since it started. It is
	// returned only after the native process has reported a measurement.
	PeakRuntimeNativeMemoryBytes ByteSize `json:"peak_runtime_native_memory_bytes,omitempty"`
	// RequiredNativeMemoryBytes The amount of memory required to load the model in bytes.
	RequiredNativeMemoryBytes ByteSize `json:"required_native_memory_bytes"`
	// RuntimeNativeMemoryBytes The sum, across the nodes the deployment runs on, of the average memory of
	// each node's inference process since it started. Unlike
	// `required_native_memory_bytes`, which is an estimate, this is a measured
	// value. It is returned only after the native process has reported a
	// measurement.
	RuntimeNativeMemoryBytes ByteSize `json:"runtime_native_memory_bytes,omitempty"`
}

func (s *TrainedModelSizeStats) UnmarshalJSON(data []byte) error {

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

		case "model_size_bytes":
			if err := dec.Decode(&s.ModelSizeBytes); err != nil {
				return fmt.Errorf("%s | %w", "ModelSizeBytes", err)
			}

		case "peak_runtime_native_memory_bytes":
			if err := dec.Decode(&s.PeakRuntimeNativeMemoryBytes); err != nil {
				return fmt.Errorf("%s | %w", "PeakRuntimeNativeMemoryBytes", err)
			}

		case "required_native_memory_bytes":
			if err := dec.Decode(&s.RequiredNativeMemoryBytes); err != nil {
				return fmt.Errorf("%s | %w", "RequiredNativeMemoryBytes", err)
			}

		case "runtime_native_memory_bytes":
			if err := dec.Decode(&s.RuntimeNativeMemoryBytes); err != nil {
				return fmt.Errorf("%s | %w", "RuntimeNativeMemoryBytes", err)
			}

		}
	}
	return nil
}

// NewTrainedModelSizeStats returns a TrainedModelSizeStats.
func NewTrainedModelSizeStats() *TrainedModelSizeStats {
	r := &TrainedModelSizeStats{}

	return r
}
