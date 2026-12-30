package openfeature

import (
	"math"
	"testing"
)

// The number getters convert between integers and floats when nothing is lost.

func TestFlagMetadataGetIntFromFloats(t *testing.T) {
	// The largest float64 below 2^63.
	belowMax := math.Nextafter(math.MaxInt64, 0)

	for name, tc := range map[string]struct {
		value   any
		want    int64
		wantErr bool
	}{
		"whole float64":              {value: 10.0, want: 10},
		"whole float32":              {value: float32(10), want: 10},
		"negative":                   {value: -7.0, want: -7},
		"zero":                       {value: 0.0, want: 0},
		"negative zero":              {value: math.Copysign(0, -1), want: 0},
		"beyond 2^53":                {value: float64(1 << 60), want: 1 << 60},
		"the lowest int64":           {value: float64(math.MinInt64), want: math.MinInt64},
		"the highest that fits":      {value: belowMax, want: int64(belowMax)},
		"fraction":                   {value: 10.5, wantErr: true},
		"negative fraction":          {value: -0.5, wantErr: true},
		"float32 fraction":           {value: float32(1.5), wantErr: true},
		"2^63":                       {value: float64(math.MaxInt64), wantErr: true},
		"below the lowest":           {value: math.Nextafter(math.MinInt64, math.Inf(-1)), wantErr: true},
		"far out of range":           {value: 1e300, wantErr: true},
		"float32 out of range":       {value: float32(1e20), wantErr: true},
		"NaN":                        {value: math.NaN(), wantErr: true},
		"positive infinity":          {value: math.Inf(1), wantErr: true},
		"negative infinity":          {value: math.Inf(-1), wantErr: true},
		"a string of a number":       {value: "10", wantErr: true},
		"an unsigned integer as was": {value: uint(10), wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := FlagMetadata{"key": tc.value}.GetInt("key")
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetInt(%v) error = %v, want error: %v", tc.value, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GetInt(%v) = %d, want %d", tc.value, got, tc.want)
			}
		})
	}
}

func TestFlagMetadataGetFloatFromIntegers(t *testing.T) {
	for name, tc := range map[string]struct {
		value   any
		want    float64
		wantErr bool
	}{
		"int":                          {value: int(10), want: 10},
		"int8":                         {value: int8(-8), want: -8},
		"int16":                        {value: int16(16), want: 16},
		"int32":                        {value: int32(32), want: 32},
		"int64":                        {value: int64(64), want: 64},
		"zero":                         {value: 0, want: 0},
		"2^53":                         {value: int64(1) << 53, want: 1 << 53},
		"-2^53":                        {value: -(int64(1) << 53), want: -(1 << 53)},
		"beyond 2^53 but exact":        {value: int64(1)<<53 + 2, want: 1<<53 + 2},
		"the lowest int64":             {value: int64(math.MinInt64), want: math.MinInt64},
		"2^53 + 1":                     {value: int64(1)<<53 + 1, wantErr: true},
		"-2^53 - 1":                    {value: -(int64(1) << 53) - 1, wantErr: true},
		"the highest int64":            {value: int64(math.MaxInt64), wantErr: true},
		"an unsigned integer as was":   {value: uint(10), wantErr: true},
		"a string of a number as was":  {value: "10", wantErr: true},
		"a boolean as before":          {value: true, wantErr: true},
		"a float64 as before":          {value: 1.5, want: 1.5},
		"a float32 as before":          {value: float32(1.5), want: 1.5},
		"a float64 beyond int64 as is": {value: 1e300, want: 1e300},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := FlagMetadata{"key": tc.value}.GetFloat("key")
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetFloat(%v) error = %v, want error: %v", tc.value, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GetFloat(%v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}
