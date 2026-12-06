package humanize

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
	"unicode"
)

// IEC Sizes.
// kibis of bits
const (
	Byte = 1 << (iota * 10)
	KiByte
	MiByte
	GiByte
	TiByte
	PiByte
	EiByte
)

// SI Sizes.
const (
	IByte = 1
	KByte = IByte * 1000
	MByte = KByte * 1000
	GByte = MByte * 1000
	TByte = GByte * 1000
	PByte = TByte * 1000
	EByte = PByte * 1000
)

var bytesSizeTable = map[string]uint64{
	"b":   Byte,
	"kib": KiByte,
	"kb":  KByte,
	"mib": MiByte,
	"mb":  MByte,
	"gib": GiByte,
	"gb":  GByte,
	"tib": TiByte,
	"tb":  TByte,
	"pib": PiByte,
	"pb":  PByte,
	"eib": EiByte,
	"eb":  EByte,
	// Without suffix
	"":   Byte,
	"ki": KiByte,
	"k":  KByte,
	"mi": MiByte,
	"m":  MByte,
	"gi": GiByte,
	"g":  GByte,
	"ti": TiByte,
	"t":  TByte,
	"pi": PiByte,
	"p":  PByte,
	"ei": EiByte,
	"e":  EByte,
}

func logn(n, b float64) float64 {
	return math.Log(n) / math.Log(b)
}

func countDigits(n int64) int {
	digits := 0
	for n != 0 {
		n /= 10
		digits += 1
	}
	return digits
}

// roundHalfUp returns round(num/den) using exact integer arithmetic (no
// floating point), via round(a/b) == floor((2a+b) / (2b)) for b > 0.
func roundHalfUp(num, den *big.Int) *big.Int {
	twoNum := new(big.Int).Lsh(num, 1)
	twoNum.Add(twoNum, den)
	twoDen := new(big.Int).Lsh(den, 1)
	return twoNum.Div(twoNum, twoDen)
}

func countDigitsBig(n *big.Int) int {
	if n.Sign() == 0 {
		return 0
	}
	return len(n.String())
}

// scaledValue returns round(s/denom * 10^digits) as a big.Int, i.e. the
// value to display scaled up so it can be printed with exactly digits
// decimal places, plus the integer-digit count of that rounded value. Using
// exact integer arithmetic throughout (rather than float64, which cannot
// exactly represent every ratio or uint64 near math.MaxUint64) avoids
// flipping the result at a .5 decimal boundary (see #182).
func scaledValue(s, denom uint64, digits int) (scaled *big.Int, intDigits int) {
	num := new(big.Int).SetUint64(s)
	tenPow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	num.Mul(num, tenPow)
	den := new(big.Int).SetUint64(denom)
	scaled = roundHalfUp(num, den)
	intPart := new(big.Int).Div(scaled, tenPow)
	return scaled, countDigitsBig(intPart)
}

// formatScaled renders scaled (a value multiplied by 10^digits, per
// scaledValue) as a fixed-point decimal string with exactly digits places.
func formatScaled(scaled *big.Int, digits int) string {
	s := scaled.String()
	if digits == 0 {
		return s
	}
	for len(s) <= digits {
		s = "0" + s
	}
	return s[:len(s)-digits] + "." + s[len(s)-digits:]
}

func humanateBytes(s uint64, base float64, minDigits int, sizes []string) string {
	if s < 10 {
		return fmt.Sprintf("%d B", s)
	}

	baseU := uint64(base)
	powers := make([]uint64, len(sizes))
	powers[0] = 1
	for i := 1; i < len(sizes); i++ {
		powers[i] = powers[i-1] * baseU
	}

	// Find the largest unit whose power doesn't exceed s, via exact integer
	// comparison rather than a floating-point logarithm.
	e := 0
	for e < len(sizes)-1 && s >= powers[e+1] {
		e++
	}

	intDigits := countDigits(int64(s / powers[e]))
	digits := max(minDigits-intDigits, 0)
	scaled, newIntDigits := scaledValue(s, powers[e], digits)

	// Rounding may have carried into an additional integer digit (e.g.
	// 9.996 -> 10.0), which means fewer decimal places should be shown
	// than originally computed.
	if newIntDigits > intDigits {
		digits = max(digits-(newIntDigits-intDigits), 0)
		scaled, _ = scaledValue(s, powers[e], digits)
	}

	// A rounded value may now equal or exceed the next unit (1000 kB ->
	// 1.0 MB). A carry can only ever push the rounded value up to exactly
	// base (never past it), since intDigits above was computed from a value
	// strictly less than base, so comparing for equality is sufficient.
	tenPow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	intPart := new(big.Int).Div(scaled, tenPow)
	if e+1 < len(sizes) && intPart.Cmp(new(big.Int).SetUint64(baseU)) >= 0 {
		e++
		digits = max(minDigits-1, 0)
		scaled = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	}

	return fmt.Sprintf("%s %s", formatScaled(scaled, digits), sizes[e])
}

// Bytes produces a human-readable representation of an SI size.
//
// See also: ParseBytes.
//
// Bytes(82854982) -> 83 MB
func Bytes(s uint64) string {
	sizes := []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	return humanateBytes(s, 1000, 2, sizes)
}

// BytesN produces a human-readable representation of an SI size.
// n specifies the total number of digits to output, including the decimal part.
// If n is less than or equal to the number of digits in the integer part, the decimal part will be omitted.
//
// See also: ParseBytes.
//
// BytesN(82854982, 3) -> 82.9 MB
// BytesN(82854982, 4) -> 82.85 MB
func BytesN(s uint64, n int) string {
	sizes := []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	return humanateBytes(s, 1000, n, sizes)
}

// IBytes produces a human-readable representation of an IEC size.
//
// See also: ParseBytes.
//
// IBytes(82854982) -> 79 MiB
func IBytes(s uint64) string {
	sizes := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	return humanateBytes(s, 1024, 2, sizes)
}

// IBytesN produces a human-readable representation of an IEC size.
// n specifies the total number of digits to output, including the decimal part.
// If n is less than or equal to the number of digits in the integer part, the decimal part will be omitted.
//
// See also: ParseBytes.
//
// IBytesN(82854982, 4)  -> 79.02 MiB
// IBytesN(123456789, 3) -> 118 MiB
// IBytesN(123456789, 6) -> 117.738 MiB
func IBytesN(s uint64, n int) string {
	sizes := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	return humanateBytes(s, 1024, n, sizes)
}

// ParseBytes parses a string representation of bytes into the number
// of bytes it represents.
//
// See Also: Bytes, IBytes.
//
// ParseBytes("42 MB") -> 42000000, nil
// ParseBytes("42 mib") -> 44040192, nil
func ParseBytes(s string) (uint64, error) {
	lastDigit := 0
	hasComma := false
	for _, r := range s {
		if !(unicode.IsDigit(r) || r == '.' || r == ',') {
			break
		}
		if r == ',' {
			hasComma = true
		}
		lastDigit++
	}

	num := s[:lastDigit]
	if hasComma {
		num = strings.Replace(num, ",", "", -1)
	}

	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, err
	}

	extra := strings.ToLower(strings.TrimSpace(s[lastDigit:]))
	if m, ok := bytesSizeTable[extra]; ok {
		// Parse whole-number inputs exactly. A float64 cannot represent
		// integers above 2^53, and the multiplication below would also reject
		// otherwise-valid values near math.MaxUint64, so route integers through
		// uint64 arithmetic with an overflow check.
		if !strings.ContainsRune(num, '.') {
			if v, perr := strconv.ParseUint(num, 10, 64); perr == nil {
				if hi, lo := bits.Mul64(v, m); hi == 0 {
					return lo, nil
				}
				return 0, fmt.Errorf("too large: %v", s)
			}
		}
		f *= float64(m)
		if f >= math.MaxUint64 {
			return 0, fmt.Errorf("too large: %v", s)
		}
		return uint64(f), nil
	}

	return 0, fmt.Errorf("unhandled size name: %v", extra)
}
