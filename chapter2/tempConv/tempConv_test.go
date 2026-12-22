package tempConv

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

// Test_ToF test for ToF, to run
//
//	cd chapter2
//	go test -run Test_ToF -v
func Test_ToF(t *testing.T) {
	boilingPointF := BoilingPointC.ToF().String()
	absoluteZeroF := AbsoluteZeroC.ToF().String()
	freezingF := FreezingPointC.ToF().String()
	assert.Equal(t, "212.00°F", boilingPointF)
	assert.Equal(t, "32.00°F", freezingF)
	assert.Equal(t, "-459.67°F", absoluteZeroF)
	t.Logf("BP = %s, FP = %s, Abs = %s", boilingPointF, freezingF, absoluteZeroF)
}

// Test_ToC test for ToC, to run
//
//	cd chapter2
//	go test -run  Test_ToC -v
func Test_ToC(t *testing.T) {
	boilingPointC := BoilingPointF.ToC().String()
	absoluteZeroC := AbsoluteZeroF.ToC().String()
	freezingC := FreezingPointF.ToC().String()
	assert.Equal(t, "100.00°C", boilingPointC)
	assert.Equal(t, "0.00°C", freezingC)
	assert.Equal(t, "-273.15°C", absoluteZeroC)
	t.Logf("BP = %s, FP = %s, Abs = %s", boilingPointC, freezingC, absoluteZeroC)
}

// ExampleFahrenheit_ToC
func ExampleFahrenheit_ToC() {
	boilingPointC := BoilingPointF.ToC().String()
	absoluteZeroC := AbsoluteZeroF.ToC().String()
	freezingC := FreezingPointF.ToC().String()
	fmt.Println(boilingPointC)
	fmt.Println(absoluteZeroC)
	fmt.Println(freezingC)
	// Output:
	// 100.00°C
	// -273.15°C
	// 0.00°C
}

// Test_absoluteZero checks that the three absolute-zero constants name the same
// temperature, and that Kelvin starts at 0 (#131).
func Test_absoluteZero(t *testing.T) {
	assert.Equal(t, Kelvin(0), AbsoluteZeroK)
	assert.InDelta(t, float64(AbsoluteZeroK), float64(AbsoluteZeroC.ToK()), 1e-9)
	assert.InDelta(t, float64(AbsoluteZeroK), float64(AbsoluteZeroF.ToK()), 1e-9)
	assert.InDelta(t, float64(AbsoluteZeroC), float64(AbsoluteZeroK.ToC()), 1e-9)
	assert.InDelta(t, float64(AbsoluteZeroF), float64(AbsoluteZeroK.ToF()), 1e-9)
}

// Test_ToK checks conversions to Kelvin and how a Kelvin prints: with a plain
// K, since the Kelvin scale takes no degree sign (#137).
func Test_ToK(t *testing.T) {
	assert.Equal(t, "373.15K", BoilingPointC.ToK().String())
	assert.Equal(t, "273.15K", FreezingPointF.ToK().String())
	assert.Equal(t, "0.00K", AbsoluteZeroK.String())
}
