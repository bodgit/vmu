package gamedb_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/bodgit/vmu/gamedb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const crazyTaxi = "CRAZYTAXI_DC"

func TestLookup(t *testing.T) {
	t.Parallel()

	tables := map[string]struct {
		filename string
		region   gamedb.Region
		want     string
	}{
		"USA":                {crazyTaxi, gamedb.USA, "MK-51035"},
		"Europe":             {crazyTaxi, gamedb.Europe, "MK-51035-50"},
		"Japan":              {crazyTaxi, gamedb.Japan, "HDR-0053"},
		"no preference":      {crazyTaxi, 0, "MK-51035"},
		"UK uses Europe":     {crazyTaxi, gamedb.UK, "MK-51035-50"},
		"only in USA":        {"BOMBERONLINE", gamedb.Europe, "MK-51065"},
		"only in Japan":      {"ZEROGNR2.SYS", gamedb.Europe, "T-20401M"},
		"own country first":  {"_ALONE4_.000", gamedb.Germany, "T-15112D-18A"},
		"demos last":         {"DEADORALIVE2", gamedb.USA, "T-3601N"},
		"duplicates last":    {"SCALIBUR_MBU", gamedb.Japan, "T-1401M"},
		"one of a few saves": {"C_TAXI02.R00", gamedb.Europe, "MK-51136-50"},
		"extra":              {"xenocrisis", gamedb.Europe, "BB-0001"},
		"extra for region":   {"TONYHAWK.SYS", gamedb.Europe, "T-40204D-50"},
		"database for US":    {"TONYHAWK.SYS", gamedb.USA, "T-40205N"},
		"wildcard":           {"TONYHAWK.GET", gamedb.Europe, "T-40204D-50"},
	}

	for name, table := range tables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := gamedb.Lookup(table.filename, table.region)
			require.NotEmpty(t, got)
			assert.Equal(t, table.want, got[0].ID)
		})
	}

	assert.Nil(t, gamedb.Lookup("ICONDATA_VMS", gamedb.USA))
}

// Catches the release being updated without running go generate.
func TestGenerated(t *testing.T) {
	t.Parallel()

	source, err := os.ReadFile("gamedb.go")
	require.NoError(t, err)

	generated, err := os.ReadFile("data.go")
	require.NoError(t, err)

	m := regexp.MustCompile(`-release (\S+) -sha256 (\S+)`).FindSubmatch(source)
	require.Len(t, m, 3)

	want := fmt.Sprintf("// Release: %s\n// SHA-256: %s\n", m[1], m[2])
	assert.Contains(t, string(generated), want, "run go generate ./...")
}

func ExampleLookup() {
	for _, game := range gamedb.Lookup("SCALIBUR_MBU", gamedb.Europe)[:2] {
		fmt.Println(game.ID, game.Title)
	}
	// Output:
	// T-1401D-50 Soulcalibur
	// T-1401N Soulcalibur
}
