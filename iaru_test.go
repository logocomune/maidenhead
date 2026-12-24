package maidenhead

import (
	"math"
	"strings"
	"testing"
	"testing/quick"
)

// IARU Region 1 VHF Handbook 11.01, section 20.2.7, PDF pages 106–107.
// https://www.iaru-r1.org/wp-content/uploads/2026/12/IARU-VHF-11.01.pdf#page=106
var iaruLocations = []struct {
	name     string
	lat, lng float64
	six, ten string
}{
	// The printed nine-character A00AA00AA omits one A from the AA field.
	{"South Pole", -90, 0, "AA00AA", "AA00AA00AA"},
	{"North Pole", 90, 0, "AR09AX", "AR09AX09AX"},
	{"Equator at Greenwich", 0, 0, "JJ00AA", "JJ00AA00AA"},
	{"Equator at antimeridian", 0, 180, "AJ00AA", "AJ00AA00AA"},
	{"Antarctica", -80, -160, "BB00AA", "BB00AA00AA"},
	{"Eiffel Tower", 48.858222, 2.2945, "JN18DU", "JN18DU55IX"},
}

func TestIARULocations(t *testing.T) {
	for _, location := range iaruLocations {
		t.Run(location.name, func(t *testing.T) {
			for _, want := range []string{location.six, location.ten} {
				got, err := UppercaseLocator(location.lat, location.lng, len(want))
				if err != nil || got != want {
					t.Errorf("UppercaseLocator = %q, %v; want %q", got, err, want)
				}
				mixed, err := Locator(location.lat, location.lng, len(want))
				if err != nil || strings.ToUpper(mixed) != want {
					t.Errorf("Locator = %q, %v; want equivalent of %q", mixed, err, want)
				}
			}
		})
	}
}

func TestIARUCoordinates(t *testing.T) {
	// The centroid headings are reversed in the table. The west/east and
	// south/north bounds identify the longitude and latitude respectively.
	for _, test := range []struct {
		locator                  string
		center                   Coordinate
		west, east, south, north float64
	}{
		{"JN18DU", Coordinate{Lat: 48.8541666667, Lng: 2.2916666667},
			2.25, 2.3333333333, 48.8333333333, 48.875},
		{"JN18DU55IX", Coordinate{Lat: 48.8582465278, Lng: 2.2946180556},
			2.2944444444, 2.2947916667, 48.8581597222, 48.8583333333},
	} {
		t.Run(test.locator, func(t *testing.T) {
			lat, lng, err := GridCenter(test.locator)
			if err != nil {
				t.Fatal(err)
			}
			cell, err := Square(test.locator)
			if err != nil {
				t.Fatal(err)
			}
			// The handbook rounds coordinates to ten decimal places.
			check := func(name string, got, want Coordinate) {
				t.Helper()
				if !(math.Abs(got.Lat-want.Lat) <= 5e-11 && math.Abs(got.Lng-want.Lng) <= 5e-11) {
					t.Errorf("%s = %+v; want %+v", name, got, want)
				}
			}
			check("GridCenter", Coordinate{Lat: lat, Lng: lng}, test.center)
			check("Center", cell.Center, test.center)
			check("TopLeft", cell.TopLeft, Coordinate{Lat: test.north, Lng: test.west})
			check("TopRight", cell.TopRight, Coordinate{Lat: test.north, Lng: test.east})
			check("BottomLeft", cell.BottomLeft, Coordinate{Lat: test.south, Lng: test.west})
			check("BottomRight", cell.BottomRight, Coordinate{Lat: test.south, Lng: test.east})
		})
	}
}

func TestIARUMixedCase(t *testing.T) {
	sameCell := func(mask uint16) bool {
		for _, location := range iaruLocations {
			for _, locator := range []string{location.six, location.ten} {
				mixed := []byte(locator)
				for i, letter := range mixed {
					if letter >= 'A' && mask&(1<<i) != 0 {
						mixed[i] += 'a' - 'A'
					}
				}
				want, err := Square(locator)
				if err != nil {
					return false
				}
				got, err := Square(string(mixed))
				if err != nil || got != want {
					return false
				}
			}
		}
		return true
	}
	if err := quick.Check(sameCell, nil); err != nil {
		t.Fatal(err)
	}
}

func FuzzIARULocator(f *testing.F) {
	for _, location := range iaruLocations {
		f.Add(location.six)
		f.Add(location.ten)
	}
	f.Fuzz(func(t *testing.T, locator string) {
		lat, lng, err := GridCenter(locator)
		if err != nil {
			return
		}
		got, err := UppercaseLocator(lat, lng, len(locator))
		if err != nil || got != strings.ToUpper(locator) {
			t.Fatalf("center of %q encodes to %q, %v", locator, got, err)
		}
	})
}
