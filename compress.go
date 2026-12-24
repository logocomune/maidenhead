package maidenhead

// http://www.w8bh.net/grid_squares.pdf
import (
	"errors"
	"math"
	"strings"
)

// Locator returns the Maidenhead locator for the given latitude and longitude and requested precision.
// The fifth and sixth characters are lowercase. Use UppercaseLocator for IARU notation.
// At either pole, all valid longitudes map to the first longitude column.
func Locator(lat, lng float64, precision int) (string, error) {
	if math.IsNaN(lat) || math.Abs(lat) > 90 {
		return "", errors.New("invalid latitude: allowed values are between -90 and 90")
	}

	if math.IsNaN(lng) || math.Abs(lng) > 180 {
		return "", errors.New("invalid longitude: allowed values are between -180 and 180")
	}

	if precision <= 0 {
		return "", errors.New("precision must be greater than zero")
	}

	if precision%2 != 0 {
		return "", errors.New("precision must be even")
	}

	if precision/2 > maxSteps {
		return "", errors.New("precision must be less or equal to 10")
	}

	if lng == lngEastwardGreenwich || math.Abs(lat) == 90 {
		lng = -lngEastwardGreenwich
	}
	row := gridIndex(lat, 1/latSubExtendedSquareWidth)
	if lat == 90 {
		// The North Pole lies on the upper edge of the final row.
		row--
	}
	column := gridIndex(lng, 1/lngSubExtendedSquareWidth)

	var buf strings.Builder
	buf.Grow(precision)

	steps := precision / 2
	for step := 0; step < steps; step++ {
		width := cellsPerStep[step]
		latIdx := row / width
		lngIdx := column / width

		if step%2 == 0 {
			lngChar := alphabet[lngIdx]
			latChar := alphabet[latIdx]
			if step == 2 {
				lngChar |= 0x20
				latChar |= 0x20
			}
			buf.WriteByte(lngChar)
			buf.WriteByte(latChar)
		} else {
			buf.WriteByte(digits[lngIdx])
			buf.WriteByte(digits[latIdx])
		}

		row %= width
		column %= width
	}

	return buf.String(), nil
}

// UppercaseLocator returns a Maidenhead locator in uppercase IARU notation.
// It accepts the same coordinates and precisions as Locator.
func UppercaseLocator(lat, lng float64, precision int) (string, error) {
	locator, err := Locator(lat, lng, precision)
	if err != nil {
		return "", err
	}
	return strings.ToUpper(locator), nil
}

func gridIndex(degrees, cellsPerDegree float64) int {
	// Apply the offset after scaling so small distances from zero survive.
	index := math.Floor(degrees * cellsPerDegree)
	// A negative exact-product residual means rounding crossed a cell boundary.
	if math.FMA(degrees, cellsPerDegree, -index) < 0 {
		index--
	}
	const halfGrid = lngEastwardGreenwich / lngSubExtendedSquareWidth
	return int(index) + halfGrid
}
