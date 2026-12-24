package maidenhead

import (
	"fmt"
	"reflect"
	"testing"
)

func TestLocatorFieldLetters(t *testing.T) {
	for _, test := range []struct {
		locator string
		wantErr bool
	}{
		{"SJ00aa", true},
		{"As", true},
		{"XA", true},
		{"rr00xx00XX", false},
	} {
		t.Run(test.locator, func(t *testing.T) {
			_, _, centerErr := GridCenter(test.locator)
			if (centerErr != nil) != test.wantErr {
				t.Errorf("GridCenter error = %v; want error %t", centerErr, test.wantErr)
			}
			_, squareErr := Square(test.locator)
			if (squareErr != nil) != test.wantErr {
				t.Errorf("Square error = %v; want error %t", squareErr, test.wantErr)
			}
		})
	}
}

func FuzzGridCenterField(f *testing.F) {
	for _, field := range []string{"AA", "rr", "XJ", "A", "ABC", "\xffJ"} {
		f.Add(field)
	}
	f.Fuzz(func(t *testing.T, field string) {
		validLetter := func(letter byte) bool {
			return (letter >= 'A' && letter <= 'R') || (letter >= 'a' && letter <= 'r')
		}
		wantValid := len(field) == 2 && validLetter(field[0]) && validLetter(field[1])
		lat, lng, err := GridCenter(field + "00xx00XX")
		if (err == nil) != wantValid {
			t.Fatalf("GridCenter field %q: error = %v; want valid %t", field, err, wantValid)
		}
		if err == nil && (lat <= -90 || lat >= 90 || lng <= -180 || lng >= 180) {
			t.Errorf("GridCenter field %q returned out-of-range center (%v, %v)", field, lat, lng)
		}
	})
}

func TestGridCenter(t *testing.T) {

	type args struct {
		locator string
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		want1   float64
		wantErr bool
	}{
		{
			name: "Locator not even",
			args: args{
				locator: "JN5",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator not empty",
			args: args{
				locator: "",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator too big",
			args: args{
				locator: "JN53dk06MK00",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator bad format #1",
			args: args{
				locator: "JNA0dk06MK",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator bad format #2",
			args: args{
				locator: "JN0Adk06MK",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator with digits instead of letters in field",
			args: args{
				locator: "12",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator with invalid letter Y in field",
			args: args{
				locator: "YA",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator with invalid letter Z in field",
			args: args{
				locator: "AZ",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Locator with special characters",
			args: args{
				locator: "@!",
			},
			want:    0,
			want1:   0,
			wantErr: true,
		},
		{
			name: "Decode field locator",
			args: args{
				locator: "AA",
			},
			want:    0 + latFieldWidth/2 - latSouthPole,
			want1:   0 + lngFieldWidth/2 - lngEastwardGreenwich,
			wantErr: false,
		},
		{
			name: "Decode field and square locator",
			args: args{
				locator: "AA00",
			},
			want:    0 + latSquareWidth/2 - latSouthPole,
			want1:   0 + lngSquareWidth/2 - lngEastwardGreenwich,
			wantErr: false,
		},
		{
			name: "Decode field, square and subsquare locator",
			args: args{
				locator: "AA00aa",
			},
			want:    0 + latSubSquareWidth/2 - latSouthPole,
			want1:   0 + lngSubSquareWidth/2 - lngEastwardGreenwich,
			wantErr: false,
		},
		{
			name: "Decode field,square, subsquare and extended subsquare locator",
			args: args{
				locator: "AA00aa00",
			},
			want:    0 + latExtendedSquareWidth/2 - latSouthPole,
			want1:   0 + lngExtendedSquareWidth/2 - lngEastwardGreenwich,
			wantErr: false,
		},
		{
			name: "Decode field,square, subsquare, extended subsquare and extended sub locator locator",
			args: args{
				locator: "AA00aa00aa",
			},
			want:    0 + latSubExtendedSquareWidth/2 - latSouthPole,
			want1:   0 + lngSubExtendedSquareWidth/2 - lngEastwardGreenwich,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := GridCenter(tt.args.locator)
			if (err != nil) != tt.wantErr {
				t.Errorf("GridCenter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GridCenter() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("GridCenter() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSquare(t *testing.T) {
	type args struct {
		locator string
	}
	var tests = []struct {
		name    string
		args    args
		want    SquareCoordinate
		wantErr bool
	}{
		{
			name: "Locator not even",
			args: args{
				locator: "JN5",
			},
			want: SquareCoordinate{},

			wantErr: true,
		},
		{
			name: "Locator not empty",
			args: args{
				locator: "",
			},
			want: SquareCoordinate{},

			wantErr: true,
		},
		{
			name: "Locator too big",
			args: args{
				locator: "JN53dk06MK00",
			},
			want: SquareCoordinate{},

			wantErr: true,
		},
		{
			name: "Decode field locator",
			args: args{
				locator: "JN",
			},
			want: SquareCoordinate{
				Center: Coordinate{
					Lat: 45.0,
					Lng: 10.0,
				},
				TopLeft: Coordinate{
					Lat: 50.0,
					Lng: 0.0,
				},
				TopRight: Coordinate{
					Lat: 50.0,
					Lng: 20.0,
				},
				BottomLeft: Coordinate{
					Lat: 40.0,
					Lng: 0.0,
				},
				BottomRight: Coordinate{
					Lat: 40.0,
					Lng: 20.0,
				},
			},

			wantErr: false,
		},
		{
			name: "Decode field and square locator",
			args: args{
				locator: "JN53",
			},
			want: SquareCoordinate{
				Center: Coordinate{
					Lat: 43.5,
					Lng: 11.0,
				},
				TopLeft: Coordinate{
					Lat: 44.0,
					Lng: 10.0,
				},
				TopRight: Coordinate{
					Lat: 44.0,
					Lng: 12.0,
				},
				BottomLeft: Coordinate{
					Lat: 43.0,
					Lng: 10.0,
				},
				BottomRight: Coordinate{
					Lat: 43.0,
					Lng: 12.0,
				},
			},

			wantErr: false,
		},
		{
			name: "Decode field, square and subsquare locator",
			args: args{
				locator: "JN53ce",
			},
			want: SquareCoordinate{
				Center: Coordinate{
					Lat: 43.1875,
					Lng: 10.208333333333332,
				},
				TopLeft: Coordinate{
					Lat: 43.208333333333336,
					Lng: 10.166666666666666,
				},
				TopRight: Coordinate{
					Lat: 43.208333333333336,
					Lng: 10.249999999999998,
				},
				BottomLeft: Coordinate{
					Lat: 43.166666666666664,
					Lng: 10.166666666666666,
				},
				BottomRight: Coordinate{
					Lat: 43.166666666666664,
					Lng: 10.249999999999998,
				},
			},

			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Square(tt.args.locator)
			if (err != nil) != tt.wantErr {
				t.Errorf("Square() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Square() got = %+v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkGridCenter(b *testing.B) {
	locators := []struct {
		name    string
		locator string
	}{
		{"Field", "JN"},
		{"Square", "JN53"},
		{"SubSquare", "JN53dk"},
		{"ExtendedSquare", "JN53dk06"},
		{"SubExtendedSquare", "JN53dk06MK"},
	}

	for _, l := range locators {
		b.Run(fmt.Sprintf("len_%s_%d", l.name, len(l.locator)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _, _ = GridCenter(l.locator)
			}
		})
	}
}

func BenchmarkSquare(b *testing.B) {
	locators := []struct {
		name    string
		locator string
	}{
		{"Field", "JN"},
		{"Square", "JN53"},
		{"SubSquare", "JN53dk"},
		{"ExtendedSquare", "JN53dk06"},
		{"SubExtendedSquare", "JN53dk06MK"},
	}

	for _, l := range locators {
		b.Run(fmt.Sprintf("len_%s_%d", l.name, len(l.locator)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = Square(l.locator)
			}
		})
	}
}
