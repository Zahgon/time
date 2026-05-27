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

package daemon

import (
	"fmt"
	"math"

	"github.com/Knetic/govaluate"
)

// MathHelp is a help message used by flags in main
const MathHelp = `When composing the -m and -w formulas, here is what you can do:
supported operations:
  evaluation is done with govaluate, please check https://github.com/Knetic/govaluate/blob/master/MANUAL.md
supported variables:
  offset (list of last offsets from GM, in ns)
  delay (list of last path delays, in ns)
  freq (list of last frequency adjustments, in PPM)
  clockaccuracy (list of clock accuracy values received from GM)
  freqchange (list of last changes in frequency)
  freqchangeabs (list of last changes in frequency, abs values)
supported functions:
  abs(value) - absolute value of single float64, for example abs(-1) = 1
  mean(values, number) - mean of list of 'number' values, for example mean(offset, 10) will take 10 elements from array 'offset' and return mean for those values
  variance(values, number) - variance of list of 'number' values, for example variance(offset, 10) will take 10 elements from array 'offset' and return variance for those values
  stddev(values, number) - standard deviation of list of 'number' values, for example stddev(offset, 10) will take 10 elements from array 'offset' and return standard deviation for those values`

const (
	// MathDefaultHistory is a default number of samples to keep
	MathDefaultHistory = 100
	// MathDefaultM is a default formula to calculate M
	MathDefaultM = "mean(clockaccuracy, 100) + abs(mean(offset, 100)) + 1.0 * stddev(offset, 100)"
	// MathDefaultW is a default formula to calculate W
	MathDefaultW = "mean(m, 100) + 4.0 * stddev(m, 100)"
	// MathDefaultDrift is a default formula to calculate default drift
	MathDefaultDrift = "1.5 * mean(freqchangeabs, 99)"
)

// Math stores our math expressions for M ans W values in two forms: string and parsed
type Math struct {
	M         string // Measurement, our value for clock quality
	mExpr     *govaluate.EvaluableExpression
	W         string // window of uncertainty, without adjustment for potential holdover
	wExpr     *govaluate.EvaluableExpression
	Drift     string // drift in PPB, for holdover multiplier calculations
	driftExpr *govaluate.EvaluableExpression
}

// Prepare will prepare all math expressions
func (m *Math) Prepare() error { _ = "STUB: not implemented"; return nil }

func mean(input []float64) float64 { _ = "STUB: not implemented"; return 0 }

func variance(input []float64) float64 { _ = "STUB: not implemented"; return 0 }

func stddev(input []float64) float64 { _ = "STUB: not implemented"; return 0 }

// convolve mixes two signals together
func convolve(input, coeffs []float64) ([]float64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var supportedVariables = []string{
	"offset",
	"delay",
	"freq",
	"m",
	"clockaccuracy",
	"freqchange",
	"freqchangeabs",
}

func isSupportedVar(varName string) bool { _ = "STUB: not implemented"; return false }

// all the functions we support in expressions
var functions = map[string]govaluate.ExpressionFunction{
	"abs": func(args ...interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("abs: wrong number of arguments: want 1, got %d", len(args))
		}
		val := args[0].(float64)
		return math.Abs(val), nil
	},
	"mean": func(args ...interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("mean: wrong number of arguments: want 2, got %d", len(args))
		}
		vals := args[0].([]float64)
		nSamples := int(args[1].(float64))
		if len(vals) < nSamples {
			return mean(vals), nil
		}
		return mean(vals[:nSamples]), nil
	},
	"variance": func(args ...interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("variance: wrong number of arguments: want 2, got %d", len(args))
		}
		vals := args[0].([]float64)
		nSamples := int(args[1].(float64))
		if len(vals) < nSamples {
			return variance(vals), nil
		}
		return variance(vals[:nSamples]), nil
	},
	"stddev": func(args ...interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("stddev: wrong number of arguments: want 2, got %d", len(args))
		}
		vals := args[0].([]float64)
		nSamples := int(args[1].(float64))
		if len(vals) < nSamples {
			return stddev(vals), nil
		}
		return stddev(vals[:nSamples]), nil
	},
}

func prepareExpression(exprStr string) (expr *govaluate.EvaluableExpression, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func prepareMathParameters(lastN []*DataPoint) map[string][]float64 {
	_ = "STUB: not implemented"
	return nil
}

func mapOfInterface(m map[string][]float64) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}
