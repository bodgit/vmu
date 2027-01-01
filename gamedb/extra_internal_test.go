package gamedb

import (
	"path"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntries(t *testing.T) {
	t.Parallel()

	for _, e := range slices.Concat(first, last) {
		_, err := path.Match(e.pattern, "")
		require.NoError(t, err, e.pattern)
		assert.LessOrEqual(t, len(e.pattern), 12, e.pattern)
		assert.NotEmpty(t, e.games, e.pattern)

		for _, g := range e.games {
			assert.NotEmpty(t, g.ID, e.pattern)
			assert.NotEmpty(t, g.Title, e.pattern)
			assert.NotZero(t, g.Region, e.pattern)
		}
	}
}

// This doesn't fail as it isn't a problem, the database is already preferred.
func TestRedundant(t *testing.T) {
	t.Parallel()

	for _, e := range last {
		found := upstream(e.pattern)

		if !slices.ContainsFunc(e.games, func(g Game) bool { return !slices.Contains(found, g) }) {
			t.Logf("%s is now in the database and can be removed", e.pattern)
		}
	}
}

func TestMatch(t *testing.T) {
	t.Parallel()

	entries := []entry{
		{"SAVE.0??", []Game{{ID: "A"}}},
		{"SAVE.001", []Game{{ID: "B"}}},
	}

	assert.Equal(t, []Game{{ID: "A"}, {ID: "B"}}, match(entries, "SAVE.001"))
	assert.Equal(t, []Game{{ID: "A"}}, match(entries, "SAVE.002"))
	assert.Nil(t, match(entries, "SAVE.01"))
	assert.Nil(t, match(entries, "save.001"))
}

func TestMerge(t *testing.T) {
	t.Parallel()

	var (
		override = Game{"OVERRIDE", "", Europe}
		database = Game{"DATABASE", "", Europe}
		usa      = Game{"USA", "", USA}
		fallback = Game{"FALLBACK", "", Europe}
		// Same game as in the database
		submitted = Game{"DATABASE", "Ours", Europe}
	)

	got := merge(Europe, []Game{override}, []Game{usa, database}, []Game{submitted, fallback})
	assert.Equal(t, []Game{override, database, fallback, usa}, got)

	// A closer region is always better
	got = merge(USA, []Game{override}, []Game{database}, []Game{usa})
	assert.Equal(t, []Game{usa, override, database}, got)

	assert.Nil(t, merge(USA, nil, nil, nil))
}
