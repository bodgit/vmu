// Package gamedb works out which Dreamcast game a file on a VMU belongs to, as
// there is nothing in the file that identifies it.
//
// The data comes from https://github.com/niemasd/GameDB-Dreamcast, which is
// licensed under the GPL-3.0, along with some additional entries.
package gamedb

import (
	"cmp"
	"slices"
)

//go:generate go run ../internal/gamedbgen -release 2026-12-29_05-33-20 -sha256 fc1a449efa337092c0bd88be25894eaf4018de2f8fb3ec961c52a21e70f8e0d5

// Region is one or more regions that a game was released in.
type Region uint16

// The regions used by the database. Europe is a release for the whole of
// Europe, rather than any one country.
const (
	USA Region = 1 << iota
	Europe
	Japan
	Australia
	France
	Germany
	India
	Italy
	Portugal
	Spain
	Taiwan
	UK
)

const pal = Europe | Australia | France | Germany | India | Italy | Portugal | Spain | UK

// A Game is one release of a game.
type Game struct {
	// ID is the product number, such as "MK-51035-50" or "T-1401N".
	ID     string
	Title  string
	Region Region
}

// distance returns how far the game is from the wanted region.
func (g Game) distance(region Region) int {
	switch {
	case g.Region&region != 0:
		return 0
	case region&pal != 0 && g.Region&Europe != 0:
		return 1
	case region&pal != 0 && g.Region&pal != 0:
		return 2 //nolint:mnd
	default:
		return 3 //nolint:mnd
	}
}

// upstream returns what the database has for the filename.
func upstream(filename string) []Game {
	indices := saves[filename]
	found := make([]Game, len(indices))

	for i, n := range indices {
		found[i] = games[n]
	}

	return found
}

// merge returns the games from every source, closest to the region first. Any
// that are equally close stay in the same order as the sources.
func merge(region Region, sources ...[]Game) []Game {
	var found []Game

	for _, g := range slices.Concat(sources...) {
		if !slices.ContainsFunc(found, func(f Game) bool { return f.ID == g.ID }) {
			found = append(found, g)
		}
	}

	slices.SortStableFunc(found, func(a, b Game) int {
		return cmp.Compare(a.distance(region), b.distance(region))
	})

	return found
}

// Lookup returns every game known to create a file with the given name, or nil
// if there aren't any. The name is case-sensitive.
//
// The best match is first. Games released in region are followed by those from
// the rest of Europe, if region is there, and then everywhere else, as not
// every game was released everywhere. Check the Region of the Game if that
// matters. Within each of those, normal releases are before any demos. Regions
// can be combined, and zero means no preference.
func Lookup(filename string, region Region) []Game {
	return merge(region, match(first, filename), upstream(filename), match(last, filename))
}
