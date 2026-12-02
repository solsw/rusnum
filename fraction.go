package rusnum

import (
	"math"
	"strconv"
	"strings"
)

// Fraction of a whole number.
type Fraction int

// Supported fractions.
const (
	NoFraction Fraction = iota
	Tenth
	Hundredth
	Thousandth
	Tenthousandth
	Hundredthousandth
	Millionth
	Tenmillionth
	Hundredmillionth
	Milliardth
	Tenmilliardth
	Hundredmilliardth
)

var fractionNumberCase = [...][3]string{
	Tenth:             {"десятая", "десятых", "десятых"},
	Hundredth:         {"сотая", "сотых", "сотых"},
	Thousandth:        {"тысячная", "тысячных", "тысячных"},
	Tenthousandth:     {"десятитысячная", "десятитысячных", "десятитысячных"},
	Hundredthousandth: {"стотысячная", "стотысячных", "стотысячных"},
	Millionth:         {"миллионная", "миллионных", "миллионных"},
	Tenmillionth:      {"десятимиллионная", "десятимиллионных", "десятимиллионных"},
	Hundredmillionth:  {"стомиллионная", "стомиллионных", "стомиллионных"},
	Milliardth:        {"миллиардная", "миллиардных", "миллиардных"},
	Tenmilliardth:     {"десятимиллиардная", "десятимиллиардных", "десятимиллиардных"},
	Hundredmilliardth: {"стомиллиардная", "стомиллиардных", "стомиллиардных"},
}

func (frac Fraction) normalized() Fraction {
	if frac < NoFraction || frac > Hundredmilliardth {
		return Hundredmilliardth
	}
	return frac
}

// decimalParts keeps the sign on the whole part and truncates or pads the
// shortest decimal fraction to the requested number of places.
func decimalParts(f float64, frac Fraction) (whole, digits string) {
	precision := -1
	if math.Trunc(f) == f {
		// Large integral floats can have a shorter, rounded decimal spelling.
		precision = 0
	}
	whole, digits, _ = strings.Cut(strconv.FormatFloat(f, 'f', precision, 64), ".")
	places := int(frac)
	digits = digits[:min(len(digits), places)]
	return whole, digits + strings.Repeat("0", places-len(digits))
}

func fractionFromStr(sfl string) Fraction {
	ss := strings.Split(sfl, ".")
	if len(ss) != 2 {
		return NoFraction
	}
	if len(ss[1]) > 10 {
		return Hundredmilliardth
	}
	return Fraction(len(ss[1]))
}

func fractionFromFloat(fl float64) Fraction {
	return fractionFromStr(strconv.FormatFloat(fl, 'f', -1, 64))
}

// yields wrong result for 1234567.89
// func fractionFromFloat2(fl float64) Fraction {
// 	_, fr := math.Modf(fl)
// 	if fr == 0 {
// 		return NoFraction
// 	}
// 	f := fl
// 	var fraction Fraction
// 	for {
// 		fraction++
// 		if fraction > Hundredmilliardth {
// 			return Hundredmilliardth
// 		}
// 		f *= 10
// 		_, fr := math.Modf(f)
// 		if fr == 0 {
// 			return fraction
// 		}
// 	}
// }
