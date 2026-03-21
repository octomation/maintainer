package contribute

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const first = "2025-12-28"
const second = "2025-12-29"

func TestBounds(t *testing.T) {
	now := dayOf("2026-01-05")
	l, e := bounds(nil, []string{first + ":4"}, now)
	require.NoError(t, e)
	require.Len(t, l, 7)
	_, e = bounds([]string{second + ":5"}, []string{first + ":4"}, now)
	require.Error(t, e)
	_, e = bounds(nil, []string{"2026-01-04:4"}, now)
	require.Error(t, e)
}
func TestReserve(t *testing.T) {
	l := limits{first: 6, second: 6}
	counts := snapshot{first: 4, second: 3}
	ahead := map[string]int{first: 2}
	v, stamp, e := project(l, counts, ahead, dayOf(first), dayOf(second).AddDate(0, 0, 1), true)
	require.NoError(t, e)
	require.Equal(t, second, stamp.Format(time.DateOnly))
	require.Equal(t, 6, v[first].Expected)
	require.Equal(t, 4, v[second].Expected)
	_, _, e = project(l, counts, ahead, dayOf(second).Add(19*time.Hour), dayOf(second).AddDate(0, 0, 1), true)
	require.Error(t, e)
	l[first] = 5
	_, _, e = project(l, counts, ahead, time.Time{}, time.Time{}, false)
	require.Error(t, e)
}
