package maidenhead

import (
	"math"
	"math/big"
	"testing"
	"testing/quick"
)

func TestLocatorInternalBoundaries(t *testing.T) {
	for _, test := range []struct {
		lat, lng float64
		want     string
	}{
		{0, 0.1, "JJ00ba20"},
		{0, -0.1, "IJ90wa70"},
		{0, math.Nextafter(-0.1, 0), "IJ90wa80"},
		{0, math.Nextafter(0.1, 0), "JJ00ba10"},
		{0.05, 0, "JJ00ab02"},
		{math.Nextafter(0.05, 0), 0, "JJ00ab01"},
		{-math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64, "II99xx99XX"},
		{math.Nextafter(-10, -90), math.Nextafter(-20, -180), "HH99xx99XX"},
		{-10, -20, "II00aa00AA"},
		{math.Nextafter(10, 0), math.Nextafter(20, 0), "JJ99xx99XX"},
		{10, 20, "KK00aa00AA"},
	} {
		got, err := Locator(test.lat, test.lng, len(test.want))
		if err != nil || got != test.want {
			t.Errorf("Locator(%v, %v, %d) = %q, %v; want %q", test.lat, test.lng, len(test.want), got, err, test.want)
		}
	}
}

// Subdivide the exact input fractions independently of the encoder's arithmetic.
func exactLocator(lat, lng float64) string {
	if lng == 180 {
		lng = -180
	}
	longitude := new(big.Rat).SetFloat64(lng)
	latitude := new(big.Rat).SetFloat64(lat)
	longitude.Add(longitude, big.NewRat(180, 1))
	latitude.Add(latitude, big.NewRat(90, 1))
	// Express both axes in longitude units so each step uses the same width.
	latitude.Mul(latitude, big.NewRat(2, 1))
	result := make([]byte, 0, 10)
	for step, width := range []*big.Rat{
		big.NewRat(20, 1), big.NewRat(2, 1), big.NewRat(1, 12),
		big.NewRat(1, 120), big.NewRat(1, 2880),
	} {
		for _, remaining := range []*big.Rat{longitude, latitude} {
			ratio := new(big.Rat).Quo(remaining, width)
			index := new(big.Int).Quo(ratio.Num(), ratio.Denom())
			result = append(result, "A0a0A"[step]+byte(index.Int64()))
			remaining.Sub(remaining, new(big.Rat).Mul(width, new(big.Rat).SetInt(index)))
		}
	}
	return string(result)
}

func matchesExactLocator(lat, lng float64) bool {
	want := exactLocator(lat, lng)
	for precision := 2; precision <= 10; precision += 2 {
		got, err := Locator(lat, lng, precision)
		if err != nil || got != want[:precision] {
			return false
		}
	}
	return true
}

func TestLocatorRandomBoundaries(t *testing.T) {
	check := func(row, column int32) bool {
		lat := float64(row%518400) / 5760
		lng := float64(column%518400) / 2880
		for _, direction := range []float64{-180, 180} {
			if !matchesExactLocator(math.Nextafter(lat, direction), math.Nextafter(lng, direction)) {
				return false
			}
		}
		return matchesExactLocator(lat, lng)
	}
	if err := quick.Check(check, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

func FuzzLocatorInternalBoundaries(f *testing.F) {
	f.Fuzz(func(t *testing.T, lat, lng float64) {
		if !(math.Abs(lat) < 90 && math.Abs(lng) <= 180) {
			t.Skip()
		}
		if !matchesExactLocator(lat, lng) {
			t.Fatalf("coordinates (%v, %v) should encode to prefixes of %q", lat, lng, exactLocator(lat, lng))
		}
	})
}
