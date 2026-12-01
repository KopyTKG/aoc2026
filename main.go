package main

import (
	"github.com/KopyTKG/aoc2026/internal/day1"
	"github.com/kopytkg/golog/v2"
)

func main() {
	golog.LOGLEVEL = golog.DEBUG
	golog.Debug("Happy code")

	err := day1.Star1()
	if err != nil {
		golog.ErrorWithStack(err)
	}

	err = day1.Star2()
	if err != nil {
		golog.ErrorWithStack(err)
	}

}
