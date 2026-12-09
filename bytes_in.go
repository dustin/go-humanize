package humanize

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// BytesIn formats s in a fixed SI or IEC unit, such as "MB" or "MiB".
// It rounds half up to at most two fractional digits and omits trailing
// zeros. Unlike Bytes and IBytes, it never switches to another unit.
// Unit names are case-insensitive; unknown units return an error.
func BytesIn(s uint64, unit string) (string, error) {
	for _, name := range [...]string{"B", "kB", "MB", "GB", "TB", "PB", "EB", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		if !strings.EqualFold(unit, name) {
			continue
		}
		scale := bytesSizeTable[strings.ToLower(name)]
		whole, remainder := s/scale, s%scale
		// Scale the remainder, not s itself: the byte count can be MaxUint64.
		hi, lo := bits.Mul64(remainder, 100)
		fraction, rest := bits.Div64(hi, lo, scale)
		if rest >= (scale+1)/2 {
			fraction++
		}
		if fraction == 100 {
			whole++
			fraction = 0
		}
		switch {
		case fraction == 0:
			return strconv.FormatUint(whole, 10) + " " + name, nil
		case fraction%10 == 0:
			return fmt.Sprintf("%d.%d %s", whole, fraction/10, name), nil
		default:
			return fmt.Sprintf("%d.%02d %s", whole, fraction, name), nil
		}
	}
	return "", fmt.Errorf("unhandled size name: %q", unit)
}
