package day1_test

import (
	"testing"

	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/KopyTKG/aoc2026/internal/day1"
)

func TestStar1(t *testing.T) {
	tests := []core.Test{
		core.Test{
			Name: "Example data 1",
			Path: "test1.txt",
			Want: 186276,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			got, err := day1.Star1(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("got [%d], want [%d]", got, tc.Want)
			}
		})
	}
}

func TestStar2(t *testing.T) {
	tests := []core.Test{
		core.Test{
			Name: "Example data 1",
			Path: "test1.txt",
			Want: 193050,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			got, err := day1.Star2(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("got [%d], want [%d]", got, tc.Want)
			}
		})
	}
}
