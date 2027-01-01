[![GitHub release](https://img.shields.io/github/v/release/bodgit/vmu)](https://github.com/bodgit/vmu/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/bodgit/vmu/build.yml?branch=main)](https://github.com/bodgit/vmu/actions?query=workflow%3ABuild)
[![Coverage Status](https://coveralls.io/repos/github/bodgit/vmu/badge.svg?branch=main)](https://coveralls.io/github/bodgit/vmu?branch=main)
[![Go Report Card](https://goreportcard.com/badge/github.com/bodgit/vmu)](https://goreportcard.com/report/github.com/bodgit/vmu)
[![GoDoc](https://godoc.org/github.com/bodgit/vmu?status.svg)](https://godoc.org/github.com/bodgit/vmu)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/bodgit/vmu)

vmu
===

A library for reading and writing Sega Dreamcast Visual Memory Unit (VMU) images.

Individual files are read and written in the Nexus (`.dci`) format.

The `gamedb` package works out which game a file belongs to, based on its name:

```go
games := gamedb.Lookup("CRAZYTAXI_DC", gamedb.Europe)
fmt.Println(games[0].ID) // MK-51035-50
```

The data is generated from [GameDB-Dreamcast](https://github.com/niemasd/GameDB-Dreamcast),
which is licensed under the GPL-3.0. Nothing else in this module uses it.

Anything missing can be added to `last` in [`gamedb/extra.go`](gamedb/extra.go) until it's in the
database. Use `first` instead to correct something that's wrong.
