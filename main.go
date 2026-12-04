package main

import (
	"github.com/KopyTKG/aoc2026/internal/day1"
	"github.com/KopyTKG/aoc2026/internal/day2"
	"github.com/KopyTKG/aoc2026/internal/day3"
	"github.com/kopytkg/golog/v2"
)

func main() {
	golog.LOGLEVEL = golog.DEBUG
	golog.Debug("Happy code")

	err := day1.Day1()
	if err != nil {
		golog.ErrorWithStack(err)
	}

	err = day2.Day2()
	if err != nil {
		golog.ErrorWithStack(err)
	}

	err = day3.Day3()
	if err != nil {
		golog.ErrorWithStack(err)
	}

}
