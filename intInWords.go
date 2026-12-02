package rusnum

import (
	"slices"

	"github.com/solsw/stringhelper"
)

const zeroInWords = "ноль"

// IntInWords returns 'n' in russian words.
// If 'withZeros' is false, zero triples are omitted.
// 'gender' determines russian grammatical gender for ones of numbers ending in 1 or 2.
func IntInWords(n int64, withZeros bool, gender GrammaticalGender) string {
	if n == 0 {
		return zeroInWords
	}
	tt := triplesInWords(n, withZeros, gender)
	slices.Reverse(tt)
	res := stringhelper.JoinSkip(tt, " ", func(s string) bool { return s == "" })
	if n < 0 {
		res = "минус " + res
	}
	return res
}
