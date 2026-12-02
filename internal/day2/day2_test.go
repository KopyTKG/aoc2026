package day2_test

import (
	"testing"

	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/KopyTKG/aoc2026/internal/day2"
)

func TestStar1(t *testing.T) {
	tests := []core.Test{
		core.Test{
			Name: "Example data 1",
			Path: "test1.txt",
			Want: 16,
		},
		core.Test{
			Name: "Example data 2",
			Path: "test2.txt",
			Want: 11,
		},
		core.Test{
			Name: "Example data 3",
			Path: "test3.txt",
			Want: 30,
		},
		core.Test{
			Name: "Example data 4",
			Path: "test4.txt",
			Want: 35,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Error(err)
			}

			sum, err := day2.Star1(file)
			if err != nil {
				t.Error(err)

			}

			if sum != tc.Want {
				t.Errorf("expexted [%d], test got [%d]", tc.Want, sum)
			}
		})
	}
}

func TestStar2(t *testing.T) {
	tests := []core.Test{
		core.Test{
			Name: "Example data 5",
			Path: "test5.txt",
			Want: 32,
		},
		core.Test{
			Name: "Example data 6",
			Path: "test6.txt",
			Want: 33,
		},
		core.Test{
			Name: "Example data 7",
			Path: "test7.txt",
			Want: 55,
		},
		core.Test{
			Name: "Example data 8",
			Path: "test8.txt",
			Want: 103,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Error(err)
			}

			sum, data, err := day2.Star2(file)
			if err != nil {
				t.Error(err)

			}

			if sum != tc.Want {
				t.Errorf("expexted [%d], test got [%d] {%s}", tc.Want, sum, data)
			}
		})
	}
}
