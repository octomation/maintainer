package contribute

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUTCMatch(t *testing.T) {
	for _, z := range []string{"Z", "+00:00", "+03:00"} {
		require.Equal(t, z != "+03:00", utcMatch(first+"T00:00:00"+z, dayOf(first)))
	}
}
