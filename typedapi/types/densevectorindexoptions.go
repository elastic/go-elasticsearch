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

	"github.com/elastic/go-elasticsearch/v9/typedapi/types/enums/densevectorindexoptionstype"
)

// DenseVectorIndexOptions type.
//
// https://github.com/elastic/elasticsearch-specification/blob/58201ec7f305e8089b99af3c56bcd7fc7474fea6/specification/_types/mapping/DenseVectorProperty.ts#L134-L235
type DenseVectorIndexOptions struct {
	// AutoCalibrate Only applicable to `bbq_disk`. When `true`, Elasticsearch automatically
	// selects the optimal quantization encoding, oversampling factor, and
	// preconditioning for each merged segment based on estimated recall
	// characteristics. Cannot be changed after the field is created.
	AutoCalibrate *bool `json:"auto_calibrate,omitempty"`
	// Bits Only applicable to `bbq_disk`. The number of bits per dimension for
	// quantization encoding. Valid values are `1`, `2`, `4`, or `7`. When no
	// `rescore_vector` is explicitly set, the default oversampling is automatically
	// adjusted based on the bits value. This setting can be changed without
	// reindexing.
	Bits *int `json:"bits,omitempty"`
	// ClusterSize Only applicable to `bbq_disk`. The number of vectors per cluster. Must be
	// between 64 and 65536.
	ClusterSize *int `json:"cluster_size,omitempty"`
	// ConfidenceInterval The confidence interval to use when quantizing the vectors. Can be any value
	// between and including `0.90` and `1.0` or exactly `0`. When the value is `0`,
	// this indicates that dynamic quantiles should be calculated for optimized
	// quantization. When between `0.90` and `1.0`, this value restricts the values
	// used when calculating the quantization thresholds.
	//
	// For example, a value of `0.95` will only use the middle `95%` of the values
	// when calculating the quantization thresholds (e.g. the highest and lowest
	// `2.5%` of values will be ignored).
	//
	// Defaults to `1/(dims + 1)` for `int8` quantized vectors and `0` for `int4`
	// for dynamic quantile calculation.
	//
	// Only applicable to `int8_hnsw`, `int4_hnsw`, `int8_flat`, and `int4_flat`
	// index types.
	ConfidenceInterval *float32 `json:"confidence_interval,omitempty"`
	// DefaultVisitPercentage Only applicable to `bbq_disk`. The percentage of clusters to visit during
	// search. Must be between 0 and 100. A value of 0 defaults to using
	// `num_candidates` for calculating the visit percentage.
	DefaultVisitPercentage *float32 `json:"default_visit_percentage,omitempty"`
	// EfConstruction The number of candidates to track while assembling the list of nearest
	// neighbors for each new node.
	//
	// Only applicable to `hnsw`, `int8_hnsw`, `bbq_hnsw`, and `int4_hnsw` index
	// types.
	EfConstruction *int `json:"ef_construction,omitempty"`
	// FlatIndexThreshold The segment document count threshold below which HNSW graph construction is
	// skipped in favor of brute-force flat search. `-1` (default) defers to format
	// defaults: `300` for `bbq_hnsw`, `150` for `hnsw`, `int8_hnsw`, and
	// `int4_hnsw`. `0` always builds the graph. A positive value overrides the
	// format default.
	//
	// Only applicable to `hnsw`, `int8_hnsw`, `int4_hnsw`, `bbq_hnsw`, and
	// `bbq_disk` index types.
	FlatIndexThreshold *int `json:"flat_index_threshold,omitempty"`
	// M The number of neighbors each node will be connected to in the HNSW graph.
	//
	// Only applicable to `hnsw`, `int8_hnsw`, `bbq_hnsw`, and `int4_hnsw` index
	// types.
	M *int `json:"m,omitempty"`
	// OnDiskMerge If `true`, direct I/O is used where possible while merging the vector data of
	// the field, so that a merge does not displace what searches keep in memory. It
	// can be changed with a mapping update, which applies to later merges.
	OnDiskMerge *bool `json:"on_disk_merge,omitempty"`
	// OnDiskRescore `true` if vector rescoring should be done on-disk
	//
	// Only applicable to `bbq_disk`, `bbq_hnsw`, `int4_hnsw`, `int8_hnsw`
	OnDiskRescore *bool `json:"on_disk_rescore,omitempty"`
	// Precondition Only applicable to `bbq_disk`. When `true`, transforms indexed vectors using
	// a random orthogonal projection before quantization, which can improve
	// accuracy when vector components are not normally distributed. Cannot be
	// changed after the field is created.
	Precondition *bool `json:"precondition,omitempty"`
	// RescoreVector The rescore vector options. This is only applicable to `bbq_disk`,
	// `bbq_hnsw`, `int4_hnsw`, `int8_hnsw`, `bbq_flat`, `int4_flat`, and
	// `int8_flat` index types.
	RescoreVector *DenseVectorIndexOptionsRescoreVector `json:"rescore_vector,omitempty"`
	// Type The type of kNN algorithm to use.
	Type densevectorindexoptionstype.DenseVectorIndexOptionsType `json:"type"`
}

func (s *DenseVectorIndexOptions) UnmarshalJSON(data []byte) error {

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

		case "auto_calibrate":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "AutoCalibrate", err)
				}
				s.AutoCalibrate = &value
			case bool:
				s.AutoCalibrate = &v
			}

		case "bits":

			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "Bits", err)
				}
				s.Bits = &value
			case float64:
				f := int(v)
				s.Bits = &f
			}

		case "cluster_size":

			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "ClusterSize", err)
				}
				s.ClusterSize = &value
			case float64:
				f := int(v)
				s.ClusterSize = &f
			}

		case "confidence_interval":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseFloat(v, 32)
				if err != nil {
					return fmt.Errorf("%s | %w", "ConfidenceInterval", err)
				}
				f := float32(value)
				s.ConfidenceInterval = &f
			case float64:
				f := float32(v)
				s.ConfidenceInterval = &f
			}

		case "default_visit_percentage":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseFloat(v, 32)
				if err != nil {
					return fmt.Errorf("%s | %w", "DefaultVisitPercentage", err)
				}
				f := float32(value)
				s.DefaultVisitPercentage = &f
			case float64:
				f := float32(v)
				s.DefaultVisitPercentage = &f
			}

		case "ef_construction":

			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "EfConstruction", err)
				}
				s.EfConstruction = &value
			case float64:
				f := int(v)
				s.EfConstruction = &f
			}

		case "flat_index_threshold":

			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "FlatIndexThreshold", err)
				}
				s.FlatIndexThreshold = &value
			case float64:
				f := int(v)
				s.FlatIndexThreshold = &f
			}

		case "m":

			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.Atoi(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "M", err)
				}
				s.M = &value
			case float64:
				f := int(v)
				s.M = &f
			}

		case "on_disk_merge":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "OnDiskMerge", err)
				}
				s.OnDiskMerge = &value
			case bool:
				s.OnDiskMerge = &v
			}

		case "on_disk_rescore":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "OnDiskRescore", err)
				}
				s.OnDiskRescore = &value
			case bool:
				s.OnDiskRescore = &v
			}

		case "precondition":
			var tmp any
			dec.Decode(&tmp)
			switch v := tmp.(type) {
			case string:
				value, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("%s | %w", "Precondition", err)
				}
				s.Precondition = &value
			case bool:
				s.Precondition = &v
			}

		case "rescore_vector":
			if err := dec.Decode(&s.RescoreVector); err != nil {
				return fmt.Errorf("%s | %w", "RescoreVector", err)
			}

		case "type":
			if err := dec.Decode(&s.Type); err != nil {
				return fmt.Errorf("%s | %w", "Type", err)
			}

		}
	}
	return nil
}

// NewDenseVectorIndexOptions returns a DenseVectorIndexOptions.
func NewDenseVectorIndexOptions() *DenseVectorIndexOptions {
	r := &DenseVectorIndexOptions{}

	return r
}

type DenseVectorIndexOptionsVariant interface {
	DenseVectorIndexOptionsCaster() *DenseVectorIndexOptions
}

func (s *DenseVectorIndexOptions) DenseVectorIndexOptionsCaster() *DenseVectorIndexOptions {
	return s
}
