# Maidenhead Locator for golang


![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/logocomune/maidenhead)
![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/logocomune/maidenhead/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/logocomune/maidenhead)](https://pkg.go.dev/github.com/logocomune/maidenhead)
[![codecov](https://codecov.io/gh/logocomune/maidenhead/graph/badge.svg?token=GGN3PHjyZV)](https://codecov.io/gh/logocomune/maidenhead)
[![Go Report Card](https://goreportcard.com/badge/github.com/logocomune/maidenhead)](https://goreportcard.com/report/github.com/logocomune/maidenhead)
[![CodeFactor](https://www.codefactor.io/repository/github/logocomune/maidenhead/badge)](https://www.codefactor.io/repository/github/logocomune/maidenhead)

The [Maidenhead Locator System](https://en.wikipedia.org/wiki/Maidenhead_Locator_System)
(a.k.a. QTH Locator and IARU Locator) is a geocode system used by amateur radio operators
to succinctly describe their geographic coordinates.

This Golang library converts latitude and longitude coordinates to and from Maidenhead locator strings.

## Installation

```console
go get github.com/logocomune/maidenhead
```

## API

### Locator

`Locator(lat, lng float64, precision int) (string, error)` converts latitude and longitude into a Maidenhead locator string with the given precision.

**Validation rules:**
- Both coordinates must be finite. `NaN` and infinities return an empty locator and an error.
- `lat` must be in the range `[-90, 90]` — endpoints included
- `lng` must be in the range `[-180, 180]`
- `+180` and `-180` return the same locator
- `precision` must be a positive even integer between `2` and `10`

At either pole, any valid longitude selects the first longitude column.
At six characters, the North Pole maps to `AR09ax` and the South Pole to
`AA00aa`. Longitude still determines the column for points near a pole.
For example, `Locator(math.Nextafter(90, 0), 0, FieldPrecision)` returns
`JR`, the field immediately south of the North Pole at longitude zero.

Cell selection uses the supplied `float64` values. At an exact internal
boundary, the eastern or northern cell includes the boundary. For example,
`Locator(0, 0.1, 8)` returns `JJ00ba20`, while the next smaller longitude,
`math.Nextafter(0.1, 0)`, gives `JJ00ba10`.

### UppercaseLocator

`UppercaseLocator(lat, lng float64, precision int) (string, error)` uses
the same validation and grid as `Locator` and returns uppercase letters
throughout, following [IARU notation](https://www.iaru-r1.org/wp-content/uploads/2026/12/IARU-VHF-11.01.pdf#page=106).

For example, `UppercaseLocator(48.858222, 2.2945, 10)` returns `JN18DU55IX`.
`Locator` returns `JN18du55IX` for the same coordinates. Both forms work
with `GridCenter` and `Square`.

#### IARU reference tests

Run `go test -run IARU ./...` to check the six locations at 6 and 10
characters and the two Paris cells in [section 20.2.7 of the IARU Region 1
VHF Handbook 11.01](https://www.iaru-r1.org/wp-content/uploads/2026/12/IARU-VHF-11.01.pdf#page=106).
The tests use `AA00AA00AA` for the South Pole because the printed example
omits one field letter. For Paris, the tests identify the centroid axes
by their bounds because the printed longitude and latitude headings are reversed.

### GridCenter

`GridCenter(locator string) (lat, lng float64, err error)` returns the center coordinates of the given Maidenhead locator.

**Validation rules:**
- `locator` must not be empty
- `locator` length must be even and at most 10 characters
- Letters are accepted in both upper and lower case
- The first pair uses letters A–R. Later letter pairs use A–X.

See [locator boundary handling](docs/locator-boundaries.md) for examples.

### Square

`Square(locator string) (SquareCoordinate, error)` returns the center and the four corner coordinates of the grid square identified by the locator. Accepts the same input as `GridCenter`.

### Types

```go
type Coordinate struct {
    Lat float64
    Lng float64
}

type SquareCoordinate struct {
    Center      Coordinate
    TopLeft     Coordinate
    TopRight    Coordinate
    BottomLeft  Coordinate
    BottomRight Coordinate
}
```

### Precision constants

| Constant | Value | Example |
|---|---|---|
| `FieldPrecision` | 2 | `JN` |
| `SquarePrecision` | 4 | `JN53` |
| `SubSquarePrecision` | 6 | `JN53dk` |
| `ExtendedSquarePrecision` | 8 | `JN53dk06` |
| `SubExtendedSquarePrecision` | 10 | `JN53dk06MK` |

## Usage

```go
package main

import (
	"fmt"
	"github.com/logocomune/maidenhead"
)

func main() {
	latitude := 43.723073
	longitude := 10.396637

	locator, _ := maidenhead.Locator(latitude, longitude, maidenhead.FieldPrecision)
	fmt.Println("Locator with field precision:", locator)
	// Output: Locator with field precision: JN

	locator, _ = maidenhead.Locator(latitude, longitude, maidenhead.SquarePrecision)
	fmt.Println("Locator with square precision:", locator)
	// Output: Locator with square precision: JN53

	locator, _ = maidenhead.Locator(latitude, longitude, maidenhead.SubSquarePrecision)
	fmt.Println("Locator with sub square precision:", locator)
	// Output: Locator with sub square precision: JN53er

	locator, _ = maidenhead.Locator(latitude, longitude, maidenhead.ExtendedSquarePrecision)
	fmt.Println("Locator with extended square precision:", locator)
	// Output: Locator with extended square precision: JN53er73

	locator, _ = maidenhead.Locator(latitude, longitude, maidenhead.SubExtendedSquarePrecision)
	fmt.Println("Locator with sub extended square precision:", locator)
	// Output: Locator with sub extended square precision: JN53er73OM

	lat, lng, _ := maidenhead.GridCenter("JN53er73OM")
	fmt.Printf("Grid center of %s is lat: %f and lng: %f\n", "JN53er73OM", lat, lng)
	// Output: Grid center of JN53er73OM is lat: 43.723003 and lng: 10.396701

	square, _ := maidenhead.Square("JN53er73OM")
	fmt.Printf("Square coordinates of %s are %+v\n", "JN53er73OM", square)
}
```

### Error handling

All functions return an `error` when given invalid input. Always check the error in production code:

```go
locator, err := maidenhead.Locator(lat, lng, maidenhead.SquarePrecision)
if err != nil {
    // handle invalid input
}

center, err := maidenhead.GridCenter("JN53dk")
if err != nil {
    // handle invalid locator
}
```
