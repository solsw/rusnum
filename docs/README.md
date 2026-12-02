# rusnum

[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/rusnum.svg)](https://pkg.go.dev/github.com/solsw/rusnum)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/rusnum)

`rusnum` spells integers and decimals in Russian and chooses the noun form for counted quantities such as `1 рубль`, `2 рубля`, and `11 рублей`.

## Quick start

With Go 1.27 or later, add the package to your module:

```sh
go get github.com/solsw/rusnum
```

```go
package main

import (
	"fmt"

	"github.com/solsw/rusnum"
)

func main() {
	fmt.Println(rusnum.IntInWords(2026, false, rusnum.Masculine))
	fmt.Println(rusnum.NInWordsRubles(21, false, false), rusnum.NKopecks(5, false))
	fmt.Println(rusnum.FloatInWordsAuto(0.29, rusnum.Whole, false, false, false))
}
```

```text
две тысячи двадцать шесть
двадцать один рубль 5 копеек
двадцать девять сотых
```

## Integers and digit groups

`IntInWords(n, withZeros, gender)` accepts the full `int64` range. Negative numbers start with `минус`. Choose the gender to match the noun being counted. For example, 21 ends in `один` with `Masculine`, `одна` with `Feminine`, and `одно` with `Neuter`. The package chooses the gender for thousands and higher groups automatically.

Set `withZeros` to include three-digit groups whose value is zero. You can also read a single group from the magnitude of a number. The following tables use names from the `rusnum` package.

| Call | Result |
| --- | --- |
| `IntInWords(1_000_002, false, Feminine)` | `один миллион две` |
| `IntInWords(1_000_002, true, Feminine)` | `один миллион ноль тысяч две` |
| `OnesInWords(-12_345, Masculine)` | `триста сорок пять` |
| `ThousandsInWords(-12_345)` | `двенадцать тысяч` |
| `ThousandsInWords(1_000_002)` | `ноль тысяч` |
| `ThousandsInWords(345)` | `""` |

The higher-group accessors are `MillionsInWords`, `MilliardsInWords`, `TrillionsInWords`, `QuadrillionsInWords`, and `QuintillionsInWords`. Each returns an empty string when the number is too small to contain that group.

## Decimals and fractions

`FloatInWords(f, frac, binder, zeroInt, zeroFrac, withZeros)` spells the whole and fractional parts separately. `FloatInFractions(f, frac, showZero)` expresses the entire value as a count of the chosen unit.

| Call | Result |
| --- | --- |
| `FloatInWords(2.35, Hundredth, Whole, false, false, false)` | `две целых тридцать пять сотых` |
| `FloatInFractions(2.35, Hundredth, false)` | `двести тридцать пять сотых` |
| `FloatInFractions(2.359, Tenth, false)` | `двадцать три десятых` |
| `FloatInWords(2, Tenth, And, false, true, false)` | `два и ноль десятых` |
| `FloatInWords(2, Tenth, And, false, false, false)` | `два` |

- **Precision.** Choose `NoFraction` for integers or a power of ten from `Tenth` through `Hundredmilliardth` (11 decimal places). Extra decimal places are truncated toward zero. `FloatInWordsAuto` and `FloatInFractionsAuto` choose precision from the shortest decimal representation of the `float64`, up to the same limit. Pass `Hundredth` explicitly when `2.50` should be read in hundredths.
- **Joining the parts.** `NoBinder` separates them with a space. `And` inserts `и` when both parts appear. `Whole` adds `целая` or `целых` to the whole part.
- **Zeros.** Set `zeroInt` to include a leading zero before a fraction, and `zeroFrac` to include a zero numerator at the chosen precision. `withZeros` applies to the whole part. For `FloatInFractions`, `showZero` controls whether a result truncated to zero is displayed.
- **Range.** Both formatters return an empty string for NaN or infinity. For `FloatInWords`, the whole part must fit in an `int64`. For `FloatInFractions`, the total count in the chosen unit must fit.

## Money, time, and other quantities

Money and time helpers can return the noun alone, the count in digits, or the count in words. The last two digits determine the noun form, so 11 and 21 take different endings.

| Call | Result |
| --- | --- |
| `Rubles(11)` | `рублей` |
| `NRubles(21, true)` | `21 рубль` |
| `NInWordsKopecks(22, true, false)` | `двадцать две копейки` |
| `NInWordsWeeks(2, true, false)` | `две недели` |
| `NDays(0, false)` | `""` |
| `NDays(0, true)` | `0 дней` |

The same three forms are available for rubles, kopecks, centuries, years, months, weeks, days, hours, minutes, seconds, milliseconds, microseconds, and nanoseconds. Magnitudes from thousands through quintillions have noun and digit forms, such as `Thousands` and `NThousands`. `Billions` and `NBillions` are aliases for the milliard forms.

For a custom noun, pass its already-inflected form to `IntAndItems` or `IntInWordsAndItems`. For example, `IntInWordsAndItems(2, true, false, Feminine, "книги")` returns `две книги`.
