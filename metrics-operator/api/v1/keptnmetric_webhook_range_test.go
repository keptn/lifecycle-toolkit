/*
Copyright 2027 The Keptn Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import "testing"

func TestKeptnMetricValidateRangeIntervalNonPositive(t *testing.T) {
	tests := []struct {
		name     string
		interval string
		step     string
	}{
		{name: "zero interval", interval: "0s", step: "1m"},
		{name: "negative interval", interval: "-5m", step: "1m"},
		{name: "zero step", interval: "5m", step: "0s"},
		{name: "negative step", interval: "5m", step: "-1m"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric := &KeptnMetric{
				Spec: KeptnMetricSpec{
					Range: &RangeSpec{
						Interval: test.interval,
						Step:     test.step,
					},
				},
			}
			if err := metric.validateRangeInterval(); err == nil {
				t.Fatalf("validateRangeInterval() returned no error for interval %q and step %q", test.interval, test.step)
			}
		})
	}
}
