package gamedb

import "path"

// An entry adds to what is in the database.
type entry struct {
	// pattern is the filename, where ? matches any one character.
	pattern string
	games   []Game
}

// Entries in first are preferred over the database, so should only be used to
// correct it.
//
//nolint:gochecknoglobals
var first = []entry{}

// The database is preferred over entries in last, which should be used for
// anything that is missing. They can be removed once the database has them,
// which TestRedundant reports.
//
//nolint:gochecknoglobals
var last = []entry{
	// Only the French release uses this name
	{"GTA2DATA.SVG", []Game{
		{"T-40502D-09", "Grand Theft Auto 2", France}, //nolint:goconst
	}},
	{"QUAKE3_ARENA", []Game{
		{"MK-51061", "Quake III: Arena", USA},
		{"MK-51061-50", "Quake III: Arena", Europe},
	}},
	// The database has some of these, but only for the US release
	{"TONYHAWK.SYS", tonyHawk()},
	{"TONYHAWK.G??", tonyHawk()},
	{"TONYHAWK.V??", tonyHawk()},
	{"xenocrisis", []Game{
		{"BB-0001", "Xeno Crisis", USA | Japan},
	}},
}

func tonyHawk() []Game {
	return []Game{
		{"T-40205N", "Tony Hawk's Pro Skater", USA},
		{"T-40204D-50", "Tony Hawk's Skateboarding", Europe},
	}
}

func match(entries []entry, filename string) []Game {
	var games []Game

	for _, e := range entries {
		// The only possible error is a bad pattern, which is tested for
		if ok, _ := path.Match(e.pattern, filename); ok {
			games = append(games, e.games...)
		}
	}

	return games
}
