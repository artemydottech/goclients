package models

import (
	"math"
	"testing"
)

func TestPriceMinorConversion(t *testing.T) {
	for _, tt := range []struct {
		price float64
		minor int64
	}{{0, 0}, {12.34, 1234}, {1.999, 200}, {1.005, 101}, {2.675, 268}, {1500, 150000}} {
		got, err := PriceMinor(tt.price)
		if err != nil || got != tt.minor {
			t.Fatalf("%v: %d %v", tt.price, got, err)
		}
	}
	for _, price := range []float64{-1, math.NaN(), math.Inf(1), 1e20} {
		if _, err := PriceMinor(price); err == nil {
			t.Fatalf("accepted %v", price)
		}
	}
}
