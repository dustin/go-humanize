package humanize

import (
	"fmt"
	"math"
	"testing"
)

func ExampleBytesIn() {
	used, _ := BytesIn(450887, "MiB")
	total, _ := BytesIn(6186598, "MiB")
	fmt.Printf("%s / %s\n", used, total)
	// Output: 0.43 MiB / 5.9 MiB
}

func TestBytesIn(t *testing.T) {
	for _, tt := range []struct {
		s    uint64
		unit string
		want string
	}{
		{0, "MiB", "0 MiB"},
		{1, "B", "1 B"},
		{5, "KB", "0.01 kB"},
		{4, "kB", "0 kB"},
		{1004999, "MB", "1 MB"},
		{1005000, "MB", "1.01 MB"},
		{1<<20 - 1, "KiB", "1024 KiB"},
		{math.MaxUint64, "kB", "18446744073709551.62 kB"},
		{math.MaxUint64, "eib", "16 EiB"},
	} {
		got, err := BytesIn(tt.s, tt.unit)
		if err != nil || got != tt.want {
			t.Errorf("BytesIn(%d, %q) = %q, %v; want %q", tt.s, tt.unit, got, err, tt.want)
		}
	}
	for _, unit := range []string{"", "M", "mib/s"} {
		if _, err := BytesIn(1, unit); err == nil {
			t.Errorf("BytesIn(1, %q) accepted an unknown unit", unit)
		}
	}
}
