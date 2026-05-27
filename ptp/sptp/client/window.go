/*
Copyright (c) Facebook, Inc. and its affiliates.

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

package client

type slidingWindow struct {
	size        int
	currentSize int
	sum         float64
	samples     []float64
	sorted      []float64
}

func newSlidingWindow(size int) *slidingWindow { _ = "STUB: not implemented"; return nil }

func (w *slidingWindow) add(sample float64) { _ = "STUB: not implemented"; return }

func (w *slidingWindow) lastSample() float64 { _ = "STUB: not implemented"; return 0 }

func (w *slidingWindow) allSamples() []float64 { _ = "STUB: not implemented"; return nil }

func mean(data []float64) float64 { _ = "STUB: not implemented"; return 0 }

func (w *slidingWindow) median() float64 { _ = "STUB: not implemented"; return 0 }

func (w *slidingWindow) mean() float64 { _ = "STUB: not implemented"; return 0 }

func (w *slidingWindow) Full() bool { _ = "STUB: not implemented"; return false }
