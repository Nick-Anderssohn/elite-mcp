package gamedata

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestPowerplayCycleStart(t *testing.T) {
	utc := func(y int, m time.Month, d, h, mi, s int) time.Time {
		return time.Date(y, m, d, h, mi, s, 0, time.UTC)
	}
	// 2026-12-10 is a Thursday.
	thursday := utc(2026, time.December, 10, 7, 0, 0)

	t.Run("midweek", func(t *testing.T) {
		got := PowerplayCycleStart(utc(2026, time.December, 15, 13, 45, 12))
		if !got.Equal(thursday) || got.Location() != time.UTC {
			t.Errorf("got %v, want %v in UTC", got, thursday)
		}
	})
	t.Run("at_the_turn_over", func(t *testing.T) {
		if got := PowerplayCycleStart(thursday); !got.Equal(thursday) {
			t.Errorf("got %v, want %v", got, thursday)
		}
	})
	t.Run("a_second_before", func(t *testing.T) {
		got := PowerplayCycleStart(thursday.Add(-time.Second))
		want := thursday.Add(-PowerplayCycleLength)
		if !got.Equal(want) {
			t.Errorf("got %v, want %v", got, want)
		}
		// The same Thursday before 07:00 belongs to the previous cycle.
		if got := PowerplayCycleStart(utc(2026, time.December, 10, 0, 0, 0)); !got.Equal(want) {
			t.Errorf("early Thursday: got %v, want %v", got, want)
		}
	})
	t.Run("another_zone", func(t *testing.T) {
		west := time.FixedZone("west", -8*3600)
		east := time.FixedZone("east", 9*3600)
		// 2026-12-09 23:30 in the west is 2026-12-10 07:30 UTC.
		in := time.Date(2026, time.December, 9, 23, 30, 0, 0, west)
		if got := PowerplayCycleStart(in); !got.Equal(thursday) || got.Location() != time.UTC {
			t.Errorf("west: got %v, want %v in UTC", got, thursday)
		}
		// 2026-12-10 15:59:59 in the east is 06:59:59 UTC, still the old cycle.
		in = time.Date(2026, time.December, 10, 15, 59, 59, 0, east)
		want := thursday.Add(-PowerplayCycleLength)
		if got := PowerplayCycleStart(in); !got.Equal(want) {
			t.Errorf("east: got %v, want %v", got, want)
		}
	})
}

func TestPowerplayRankMerits(t *testing.T) {
	t.Run("first_five", func(t *testing.T) {
		want := []int64{0, 2000, 5000, 9000, 15000}
		for i, w := range want {
			got, ok := PowerplayRankMerits(i + 1)
			if !ok || got != w {
				t.Errorf("rank %d: got %d, %v; want %d", i+1, got, ok, w)
			}
		}
	})
	t.Run("above_five", func(t *testing.T) {
		for rank, w := range map[int]int64{6: 23000, 7: 31000, 10: 55000} {
			got, ok := PowerplayRankMerits(rank)
			if !ok || got != w {
				t.Errorf("rank %d: got %d, %v; want %d", rank, got, ok, w)
			}
		}
	})
	t.Run("rank_100", func(t *testing.T) {
		got, ok := PowerplayRankMerits(100)
		if want := int64(15000 + 8000*95); !ok || got != want {
			t.Errorf("got %d, %v; want %d", got, ok, want)
		}
	})
	t.Run("below_one", func(t *testing.T) {
		for _, rank := range []int{0, -1, math.MinInt} {
			if got, ok := PowerplayRankMerits(rank); ok || got != 0 {
				t.Errorf("rank %d: got %d, %v; want 0, false", rank, got, ok)
			}
		}
	})
	t.Run("above_the_bound", func(t *testing.T) {
		if _, ok := PowerplayRankMerits(1_000_000); !ok {
			t.Error("rank 1,000,000 is the bound and must be given")
		}
		for _, rank := range []int{1_000_001, math.MaxInt} {
			if got, ok := PowerplayRankMerits(rank); ok || got != 0 {
				t.Errorf("rank %d: got %d, %v; want 0, false", rank, got, ok)
			}
		}
	})
	t.Run("rank_of_merits", func(t *testing.T) {
		cases := []struct {
			merits int64
			want   int
		}{
			{math.MinInt64, 1}, {-1, 1}, {0, 1}, {1999, 1}, {2000, 2}, {4999, 2},
			{5000, 3}, {8999, 3}, {9000, 4}, {14999, 4}, {15000, 5}, {22999, 5},
			{23000, 6}, {30999, 6}, {31000, 7}, {math.MaxInt64, 1_000_000},
		}
		for _, c := range cases {
			if got := PowerplayRankOf(c.merits); got != c.want {
				t.Errorf("PowerplayRankOf(%d) = %d, want %d", c.merits, got, c.want)
			}
		}
		// It is the inverse of PowerplayRankMerits.
		for _, rank := range []int{1, 2, 3, 4, 5, 6, 50, 999_999, 1_000_000} {
			m, _ := PowerplayRankMerits(rank)
			if got := PowerplayRankOf(m); got != rank {
				t.Errorf("PowerplayRankOf(merits of %d) = %d", rank, got)
			}
			if rank > 1 {
				if got := PowerplayRankOf(m - 1); got != rank-1 {
					t.Errorf("PowerplayRankOf(merits of %d - 1) = %d, want %d", rank, got, rank-1)
				}
			}
		}
	})
}

func TestReputationBand(t *testing.T) {
	t.Run("each_band", func(t *testing.T) {
		cases := map[float64]string{
			-100: "hostile", -95.5: "hostile", -60: "unfriendly", 0: "neutral",
			20: "cordial", 60: "friendly", 100: "allied",
		}
		for v, want := range cases {
			if got, ok := ReputationBand(v); !ok || got != want {
				t.Errorf("ReputationBand(%v) = %q, %v; want %q", v, got, ok, want)
			}
		}
		want := []string{"hostile", "unfriendly", "neutral", "cordial", "friendly", "allied"}
		if got := ReputationBands(); !slices.Equal(got, want) {
			t.Errorf("ReputationBands() = %v, want %v", got, want)
		}
	})
	t.Run("thresholds", func(t *testing.T) {
		cases := []struct {
			v    float64
			want string
		}{
			{-90.0001, "hostile"}, {-90, "unfriendly"},
			{-35.0001, "unfriendly"}, {-35, "neutral"},
			{3.9999, "neutral"}, {4, "cordial"},
			{34.9999, "cordial"}, {35, "friendly"},
			{89.9999, "friendly"}, {90, "allied"},
		}
		for _, c := range cases {
			if got, ok := ReputationBand(c.v); !ok || got != c.want {
				t.Errorf("ReputationBand(%v) = %q, %v; want %q", c.v, got, ok, c.want)
			}
		}
	})
	t.Run("out_of_range", func(t *testing.T) {
		for _, v := range []float64{-100.0001, 100.0001, math.Inf(1), math.Inf(-1), math.NaN()} {
			if got, ok := ReputationBand(v); ok || got != "" {
				t.Errorf("ReputationBand(%v) = %q, %v; want empty, false", v, got, ok)
			}
		}
	})
}
