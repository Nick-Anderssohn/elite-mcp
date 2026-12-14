package searchtools

import (
	"strconv"
	"testing"
	"time"
)

// FutureSkew and AgeUnknownSentence give the tests of package
// searchtools_test the skew an age allows and the sentence every description
// with an age holds.
const (
	FutureSkew         = futureSkew
	AgeUnknownSentence = ageUnknownSentence
)

// TestFutureSkewIsFiveMinutes holds futureSkew to the five minutes that the
// schema texts and ageUnknownSentence say in words.
func TestFutureSkewIsFiveMinutes(t *testing.T) {
	if futureSkew != 5*time.Minute {
		t.Errorf("futureSkew is %v: the texts say five minutes", futureSkew)
	}
}

// TestAges holds ageHours and ageDays: whole units for a past time, 0 for a
// time up to futureSkew after now, and no age for a later one.
func TestAges(t *testing.T) {
	now := time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		updated   time.Time
		wantHours *int64
		wantDays  *int64
	}{
		{"past", now.Add(-(49*time.Hour + 59*time.Minute)), ptr(49), ptr(2)},
		{"now", now, ptr(0), ptr(0)},
		{"within_skew", now.Add(4 * time.Minute), ptr(0), ptr(0)},
		{"at_skew", now.Add(futureSkew), ptr(0), ptr(0)},
		{"past_skew", now.Add(futureSkew + time.Second), nil, nil},
		{"far_future", now.Add(170 * 365 * 24 * time.Hour), nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ageHours(c.updated, now); !sameAge(got, c.wantHours) {
				t.Errorf("ageHours = %s, want %s", showAge(got), showAge(c.wantHours))
			}
			if got := ageDays(c.updated, now); !sameAge(got, c.wantDays) {
				t.Errorf("ageDays = %s, want %s", showAge(got), showAge(c.wantDays))
			}
		})
	}
}

func ptr(v int64) *int64 { return &v }

func sameAge(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func showAge(a *int64) string {
	if a == nil {
		return "no age"
	}
	return strconv.FormatInt(*a, 10)
}
