package maidenhead

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"testing/quick"
)

func TestLocatorNonFinite(t *testing.T) {
	for _, test := range []struct {
		name     string
		lat, lng float64
	}{
		{"latitude NaN", math.NaN(), 10},
		{"longitude NaN", 45, math.NaN()},
		{"both NaN", math.NaN(), math.NaN()},
		{"infinite latitude", math.Inf(1), 0},
		{"infinite longitude", 0, math.Inf(-1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Locator(test.lat, test.lng, SubSquarePrecision)
			if err == nil || got != "" {
				t.Fatalf("got %q, %v; want empty locator and error", got, err)
			}
		})
	}
}

func TestLocatorNaNBits(t *testing.T) {
	rejectsNaN := func(bits uint64) bool {
		// Set every exponent bit and a nonzero payload, preserving the random sign.
		value := math.Float64frombits(bits | 0x7ff0000000000001)
		for precision := FieldPrecision; precision <= SubExtendedSquarePrecision; precision += 2 {
			latResult, latErr := Locator(value, 0, precision)
			lngResult, lngErr := Locator(0, value, precision)
			if latErr == nil || lngErr == nil || latResult != "" || lngResult != "" {
				return false
			}
		}
		return true
	}
	if err := quick.Check(rejectsNaN, nil); err != nil {
		t.Fatal(err)
	}
}

func FuzzLocatorNonFinite(f *testing.F) {
	f.Fuzz(func(t *testing.T, other float64, precision int) {
		for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			for _, pair := range [][2]float64{{invalid, other}, {other, invalid}} {
				got, err := Locator(pair[0], pair[1], precision)
				if err == nil || got != "" {
					t.Fatalf("Locator(%v, %v, %d) = %q, %v", pair[0], pair[1], precision, got, err)
				}
			}
		}
	})
}

func TestLocatorPoles(t *testing.T) {
	for _, test := range []struct {
		lat  float64
		want string
	}{
		{-90, "AA00aa00AA"},
		{90, "AR09ax09AX"},
		{math.Nextafter(-90, 0), "JA00aa00AA"},
	} {
		for precision := 2; precision <= 10; precision += 2 {
			got, err := Locator(test.lat, 0, precision)
			if err != nil || got != test.want[:precision] {
				t.Errorf("Locator(%v, 0, %d) = %q, %v; want %q", test.lat, precision, got, err, test.want[:precision])
			}
		}
	}
}

func TestPolarLongitudeIndependence(t *testing.T) {
	check := func(microdegrees int32) bool {
		lng := float64(microdegrees%180000001) / 1e6
		for _, lat := range []float64{-90, 90} {
			got, err := Locator(lat, lng, SubExtendedSquarePrecision)
			if err != nil {
				return false
			}
			want, err := Locator(lat, -180, SubExtendedSquarePrecision)
			if err != nil || got != want {
				return false
			}
		}
		return true
	}
	if err := quick.Check(check, nil); err != nil {
		t.Fatal(err)
	}
}

func FuzzLocatorPoles(f *testing.F) {
	f.Fuzz(func(t *testing.T, lng float64, precision int) {
		valid := math.Abs(lng) <= 180 && precision >= 2 && precision <= 10 && precision%2 == 0
		for _, lat := range []float64{-90, 90} {
			got, err := Locator(lat, lng, precision)
			if !valid {
				if err == nil || got != "" {
					t.Fatalf("Locator(%v, %v, %d) = %q, %v; expected rejection", lat, lng, precision, got, err)
				}
				continue
			}
			want := "AA00aa00AA"
			if lat > 0 {
				want = "AR09ax09AX"
			}
			if err != nil || got != want[:precision] {
				t.Fatalf("Locator(%v, %v, %d) = %q, %v; want %q", lat, lng, precision, got, err, want[:precision])
			}
		}
	})
}

func TestLocatorBelowNorthPole(t *testing.T) {
	lat := math.Nextafter(90, 0)
	for _, want := range []string{"JR", "JR09", "JR09ax", "JR09ax09", "JR09ax09AX"} {
		got, err := Locator(lat, 0, len(want))
		if err != nil || got != want {
			t.Errorf("Locator(%v, 0, %d) = %q, %v; want %q", lat, len(want), got, err, want)
		}
	}
}

func TestLocatorNorthernmostRow(t *testing.T) {
	inLastRow := func(microdegrees int32) bool {
		lng := float64(microdegrees%180000001) / 1e6
		got, err := Locator(math.Nextafter(90, 0), lng, SubExtendedSquarePrecision)
		if err != nil || len(got) != SubExtendedSquarePrecision {
			return false
		}
		return string([]byte{got[1], got[3], got[5], got[7], got[9]}) == "R9x9X"
	}
	if err := quick.Check(inLastRow, nil); err != nil {
		t.Fatal(err)
	}
}

func FuzzLocatorBelowNorthPole(f *testing.F) {
	f.Fuzz(func(t *testing.T, offset uint32, lng float64) {
		if math.IsNaN(lng) || math.Abs(lng) > 180 {
			t.Skip()
		}
		// Even 2^32 float64 steps below 90 stay within the northernmost 10-character cell.
		lat := math.Float64frombits(math.Float64bits(90) - 1 - uint64(offset))
		for precision := FieldPrecision; precision <= SubExtendedSquarePrecision; precision += 2 {
			got, err := Locator(lat, lng, precision)
			if err != nil || len(got) != precision {
				t.Fatalf("Locator(%v, %v, %d) = %q, %v", lat, lng, precision, got, err)
			}
			cell, err := Square(got)
			if err != nil || cell.TopLeft.Lat < lat || cell.BottomLeft.Lat > lat {
				t.Fatalf("Square(%q) = %+v, %v; want latitude %v", got, cell, err, lat)
			}
		}
	})
}

func TestLocatorAntimeridian(t *testing.T) {
	for _, precision := range []int{2, 4, 6, 8, 10} {
		t.Run(fmt.Sprint(precision), func(t *testing.T) {
			west, err := Locator(0, -180, precision)
			if err != nil || !strings.HasPrefix(west, "AJ") {
				t.Fatalf("Locator at -180 = %q, %v; want prefix AJ", west, err)
			}
			east, err := Locator(0, 180, precision)
			if err != nil || east != west {
				t.Errorf("Locator at +180 = %q, %v; want %q", east, err, west)
			}
			nearEast, err := Locator(0, math.Nextafter(180, 0), precision)
			if err != nil || !strings.HasPrefix(nearEast, "RJ") {
				t.Errorf("Locator just below +180 = %q, %v; want prefix RJ", nearEast, err)
			}
		})
	}
}

func TestLocator(t *testing.T) {

	testLat := 43.443534
	testLng := 10.254315
	testLocator := "JN53dk06MK"

	type args struct {
		lat      float64
		lng      float64
		gridSize int
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "Immediately above the North Pole",
			args: args{
				lat:      math.Nextafter(90, 180),
				lng:      0,
				gridSize: SquarePrecision,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Bad latitude 02",
			args: args{
				lat:      91,
				lng:      0,
				gridSize: SquarePrecision,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Bad latitude 03",
			args: args{
				lat:      -91,
				lng:      0,
				gridSize: SquarePrecision,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Bad longitude 01",
			args: args{
				lat:      0,
				lng:      180.1,
				gridSize: SquarePrecision,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Longitude 180",
			args: args{
				lat:      0,
				lng:      180,
				gridSize: SubSquarePrecision,
			},
			want:    "AJ00aa",
			wantErr: false,
		},
		{
			name: "Longitude 180 extended",
			args: args{
				lat:      45.5,
				lng:      180,
				gridSize: ExtendedSquarePrecision,
			},
			want:    "AN05am00",
			wantErr: false,
		},
		{
			name: "Bad longitude 02",
			args: args{
				lat:      0,
				lng:      -180.1,
				gridSize: SquarePrecision,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Grid size not even",
			args: args{
				lat:      0,
				lng:      0,
				gridSize: 5,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Grid size bigger than 10",
			args: args{
				lat:      0,
				lng:      0,
				gridSize: 12,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Grid size zero",
			args: args{
				lat:      0,
				lng:      0,
				gridSize: 0,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Grid size negative",
			args: args{
				lat:      0,
				lng:      0,
				gridSize: -2,
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "Grid size 2",
			args: args{
				lat:      testLat,
				lng:      testLng,
				gridSize: FieldPrecision,
			},
			want:    testLocator[0:FieldPrecision],
			wantErr: false,
		},

		{
			name: "Grid size 4",
			args: args{
				lat:      testLat,
				lng:      testLng,
				gridSize: SquarePrecision,
			},
			want:    testLocator[0:SquarePrecision],
			wantErr: false,
		},
		{
			name: "Grid size 6",
			args: args{
				lat:      testLat,
				lng:      testLng,
				gridSize: SubSquarePrecision,
			},
			want:    testLocator[0:SubSquarePrecision],
			wantErr: false,
		},
		{
			name: "Grid size 8",
			args: args{
				lat:      testLat,
				lng:      testLng,
				gridSize: ExtendedSquarePrecision,
			},
			want:    testLocator[0:ExtendedSquarePrecision],
			wantErr: false,
		},
		{
			name: "Grid size 10",
			args: args{
				lat:      testLat,
				lng:      testLng,
				gridSize: SubExtendedSquarePrecision,
			},
			want:    testLocator[0:SubExtendedSquarePrecision],
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Locator(tt.args.lat, tt.args.lng, tt.args.gridSize)
			if (err != nil) != tt.wantErr {
				t.Errorf("Locator() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Locator() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkLocator(b *testing.B) {
	precisions := []struct {
		name      string
		precision int
	}{
		{"Field", FieldPrecision},
		{"Square", SquarePrecision},
		{"SubSquare", SubSquarePrecision},
		{"ExtendedSquare", ExtendedSquarePrecision},
		{"SubExtendedSquare", SubExtendedSquarePrecision},
	}

	lat := 43.443534
	lng := 10.254315

	for _, p := range precisions {
		b.Run(fmt.Sprintf("precision_%s_%d", p.name, p.precision), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = Locator(lat, lng, p.precision)
			}
		})
	}
}
