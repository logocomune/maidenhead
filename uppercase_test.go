package maidenhead

import (
	"math"
	"strings"
	"testing"
	"testing/quick"
)

func TestLocatorCaseCompatibility(t *testing.T) {
	for _, want := range []string{"JN", "JN18", "JN18du", "JN18du55", "JN18du55IX"} {
		got, err := Locator(48.858222, 2.2945, len(want))
		if err != nil || got != want {
			t.Fatalf("Locator at precision %d = %q, %v; want %q", len(want), got, err, want)
		}
		mixed, err := Square(got)
		if err != nil {
			t.Fatal(err)
		}
		uppercase, err := UppercaseLocator(48.858222, 2.2945, len(want))
		if err != nil || uppercase != strings.ToUpper(want) {
			t.Fatalf("UppercaseLocator at precision %d = %q, %v; want %q", len(want), uppercase, err, strings.ToUpper(want))
		}
		upper, err := Square(uppercase)
		if err != nil || upper != mixed {
			t.Errorf("case changed the decoded square for %q: %+v, %v", got, upper, err)
		}
	}
}

func TestUppercaseLocatorErrors(t *testing.T) {
	for _, test := range []struct {
		lat, lng  float64
		precision int
	}{
		{math.NaN(), 0, 6}, {0, math.Inf(1), 6},
		{91, 0, 6}, {0, -181, 6},
		{0, 0, -2}, {0, 0, 0}, {0, 0, 3}, {0, 0, 12},
	} {
		got, err := UppercaseLocator(test.lat, test.lng, test.precision)
		if err == nil || got != "" {
			t.Errorf("UppercaseLocator(%+v) = %q, %v; want empty locator and error", test, got, err)
		}
	}
}

func TestUppercaseLocatorRoundTrip(t *testing.T) {
	roundTrip := func(row, column int32) bool {
		lat := float64(row%90000001) / 1e6
		lng := float64(column%180000001) / 1e6
		for precision := 2; precision <= 10; precision += 2 {
			locator, err := UppercaseLocator(lat, lng, precision)
			if err != nil || len(locator) != precision || locator != strings.ToUpper(locator) {
				return false
			}
			centerLat, centerLng, err := GridCenter(locator)
			if err != nil {
				return false
			}
			again, err := UppercaseLocator(centerLat, centerLng, precision)
			if err != nil || again != locator {
				return false
			}
		}
		return true
	}
	if err := quick.Check(roundTrip, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

func FuzzUppercaseLocator(f *testing.F) {
	f.Fuzz(func(t *testing.T, lat, lng float64, precision int) {
		mixed, originalErr := Locator(lat, lng, precision)
		upper, err := UppercaseLocator(lat, lng, precision)
		if originalErr != nil {
			if err == nil || err.Error() != originalErr.Error() || upper != "" {
				t.Fatalf("got %q, %v; want empty locator and %v", upper, err, originalErr)
			}
			return
		}
		if err != nil || upper != strings.ToUpper(mixed) {
			t.Fatalf("got %q, %v; want uppercase form of %q", upper, err, mixed)
		}
	})
}
