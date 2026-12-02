package rusnum

import (
	"strconv"
	"strings"
)

// Binder of integer and fractional parts.
type Binder int

const (
	NoBinder Binder = iota
	// And separates integer and fractional parts with russian for 'and'.
	And
	// Whole separates integer and fractional parts with russian for 'whole'.
	Whole
)

var (
	wholeNumberCase = [3]string{"целая", "целых", "целых"}
)

// FloatInWords returns 'f' in russian words.
// If f's integer part is 0 and 'zeroInt' is false, no integer part is returned.
// If f's fractional part is 0 and 'zeroFrac' is false, no fractional part is returned (see [FloatInFractions]).
// 'withZeros' is used by f's integer part (see [IntInWords]).
// It returns an empty string for non-finite inputs or integer parts outside the int64 range.
func FloatInWords(f float64, frac Fraction, binder Binder, zeroInt, zeroFrac, withZeros bool) string {
	frac = frac.normalized()
	whole, digits := decimalParts(f, frac)
	wholesF, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return ""
	}
	sfrac := ""
	if frac != NoFraction {
		numOfFracs, _ := strconv.ParseInt(digits, 10, 64) // at most 11 decimal digits
		if numOfFracs != 0 || zeroFrac {
			sfrac = IntInWords(numOfFracs, false, Feminine) + " " + fractionNumberCase[frac][getNumeralNumberCase(numOfFracs)]
		}
	}
	var sb strings.Builder
	if wholesF == 0 && !zeroInt && len(sfrac) > 0 {
		sb.WriteString(sfrac)
	} else {
		gender := Masculine
		if binder == Whole {
			gender = Feminine
		}
		sb.WriteString(IntInWords(wholesF, withZeros, gender))
		switch binder {
		case And:
			if len(sfrac) > 0 {
				sb.WriteString(" и")
			}
		case Whole:
			sb.WriteString(" ")
			sb.WriteString(wholeNumberCase[getNumeralNumberCase(wholesF)])
		}
		if len(sfrac) > 0 {
			sb.WriteString(" ")
			sb.WriteString(sfrac)
		}
	}
	if f < 0 && wholesF == 0 {
		return "минус " + sb.String()
	}
	return sb.String()
}

// FloatInWordsAuto is like [FloatInWords] but determines the [Fraction] automatically.
func FloatInWordsAuto(f float64, binder Binder, zeroInt, zeroFrac, withZeros bool) string {
	return FloatInWords(f, fractionFromFloat(f), binder, zeroInt, zeroFrac, withZeros)
}

// FloatInFractions returns 'f' expressed in 'fracs' in russian words.
// If result is 0 and 'showZero' is false, empty string is returned.
// It also returns an empty string for non-finite inputs or fraction counts outside the int64 range.
func FloatInFractions(f float64, frac Fraction, showZero bool) string {
	frac = frac.normalized()
	whole, digits := decimalParts(f, frac)
	numOfFracs, err := strconv.ParseInt(whole+digits, 10, 64)
	if err != nil || (numOfFracs == 0 && !showZero) {
		return ""
	}
	if frac == NoFraction {
		return IntInWords(numOfFracs, false, Masculine)
	}
	r := IntInWords(numOfFracs, false, Feminine) + " " + fractionNumberCase[frac][getNumeralNumberCase(numOfFracs)]
	if f < 0 && numOfFracs == 0 {
		return "минус " + r
	}
	return r
}

// FloatInFractionsAuto is like [FloatInFractions] but determines the [Fraction] automatically.
func FloatInFractionsAuto(f float64, showZero bool) string {
	return FloatInFractions(f, fractionFromFloat(f), showZero)
}
