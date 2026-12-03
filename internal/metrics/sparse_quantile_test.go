package metrics

// valueAtQuantile must return exactly what hdrhistogram-go's ValueAtQuantile
// returns for the same data, for every quantile classload reports. The
// library is the oracle: build real histograms, export them sparse, compare.

import (
	"math/rand"
	"testing"

	"github.com/HdrHistogram/hdrhistogram-go"
)

func TestSparseQuantileEmpty(t *testing.T) {
	for _, d := range []HistData{{}, newHistData(), {Lo: 1000, Hi: hMax, Sig: 3, Counts: map[int]int64{}}} {
		if got := d.valueAtQuantile(95); got != 0 {
			t.Fatalf("empty sparse histogram: got %d, want 0", got)
		}
	}
}

func TestSparseQuantileMatchesHDR(t *testing.T) {
	geoms := []struct {
		lo  int64
		hi  int64
		sig int
	}{{1, hMax, 2}, {1000, hMax, 3}, {10, hMax, 5}, {1000, 60 * 1e9, 2}}
	quantiles := []float64{0, 1, 25, 50, 75, 90, 95, 99, 99.9, 99.99, 100}
	rng := rand.New(rand.NewSource(20261202))
	for _, g := range geoms {
		for dist := 0; dist < 80; dist++ {
			h := hdrhistogram.New(g.lo, g.hi, g.sig)
			// mixture: small values, mid-range, huge outliers, and exact
			// power-of-two bucket boundaries where rounding shows
			n := 1 + rng.Intn(4000)
			for i := 0; i < n; i++ {
				var v int64
				switch rng.Intn(6) {
				case 0:
					v = int64(rng.Intn(int(g.lo) + 2))
				case 1:
					v = g.lo + int64(rng.Intn(1_000_000))
				case 2:
					v = int64(rng.Int63n(g.hi/2) + 1)
				case 3:
					v = int64(1) << uint(rng.Intn(40))
				case 4:
					v = g.hi - int64(rng.Intn(1000))
				default:
					v = int64(rng.Intn(100))
				}
				if v < 1 {
					v = 1
				}
				if err := h.RecordValue(v); err != nil {
					continue // above the trackable range: never recorded
				}
			}
			d := histData(h)
			for _, q := range quantiles {
				want := h.ValueAtQuantile(q)
				if got := d.valueAtQuantile(q); got != want {
					t.Fatalf("geom %+v dist %d q=%v total=%d: sparse %d, hdr %d",
						g, dist, q, h.TotalCount(), got, want)
				}
			}
			// a few random fractional quantiles too
			for i := 0; i < 5; i++ {
				q := rng.Float64() * 100
				want := h.ValueAtQuantile(q)
				if got := d.valueAtQuantile(q); got != want {
					t.Fatalf("geom %+v dist %d q=%v total=%d: sparse %d, hdr %d",
						g, dist, q, h.TotalCount(), got, want)
				}
			}
		}
	}
}

func TestSparseQuantileMatchesHDRAfterAdd(t *testing.T) {
	// The merged path: two sparse histograms added together must read the
	// same quantiles as the merged HDR histogram.
	rng := rand.New(rand.NewSource(7))
	for trial := 0; trial < 60; trial++ {
		a, b := hdrhistogram.New(1000, hMax, 3), hdrhistogram.New(1000, hMax, 3)
		for i := 0; i < 1+rng.Intn(3000); i++ {
			_ = a.RecordValue(int64(rng.Intn(5_000_000) + 1))
		}
		for i := 0; i < 1+rng.Intn(3000); i++ {
			_ = b.RecordValue(int64(rng.Intn(5_000_000) + 1))
		}
		da, db := histData(a), histData(b)
		da.Add(db)
		a.Merge(b)
		for _, q := range []float64{50, 95, 99, 99.9} {
			if got, want := da.valueAtQuantile(q), a.ValueAtQuantile(q); got != want {
				t.Fatalf("trial %d q=%v: merged sparse %d, merged hdr %d", trial, q, got, want)
			}
		}
	}
}
