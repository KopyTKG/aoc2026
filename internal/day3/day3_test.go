package day3_test

import (
	"testing"

	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/KopyTKG/aoc2026/internal/day3"
)

func TestStar1(t *testing.T) {
	tests := []core.Test{
		core.Test{
			Name: "Example data 1",
			Path: "test1.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 2",
			Path: "test2.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 3",
			Path: "test3.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 4",
			Path: "test4.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 5",
			Path: "test5.txt",
			Want: 2,
		},
		core.Test{
			Name: "Example data 6",
			Path: "test6.txt",
			Want: 2,
		},
		core.Test{
			Name: "Example data 7",
			Path: "test7.txt",
			Want: 2,
		},
		core.Test{
			Name: "Example data 8",
			Path: "test8.txt",
			Want: 2,
		},
		core.Test{
			Name: "Example data 9",
			Path: "test9.txt",
			Want: 5,
		},
		core.Test{
			Name: "Example data 10",
			Path: "test10.txt",
			Want: 30,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Error(err)
			}

			sum, err := day3.Star1(file)
			if err != nil {
				t.Error(err)

			}
			if sum == -1 {
				t.Skip("Not implemented")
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
			Name: "Example data 11",
			Path: "test11.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 12",
			Path: "test12.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 13",
			Path: "test13.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 14",
			Path: "test14.txt",
			Want: 1,
		},
		core.Test{
			Name: "Example data 15",
			Path: "test15.txt",
			Want: 6,
		},
		core.Test{
			Name: "Example data 16",
			Path: "test16.txt",
			Want: 6,
		},
		core.Test{
			Name: "Example data 17",
			Path: "test17.txt",
			Want: 5,
		},
		core.Test{
			Name: "Example data 18",
			Path: "test18.txt",
			Want: 196,
		},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			file := core.NewFile(tc.Path)
			err := file.ReadAll()
			if err != nil {
				t.Error(err)
			}

			sum, err := day3.Star2(file)
			if err != nil {
				t.Error(err)

			}
			if sum == -1 {
				t.Skip("Not implemented")
			}

			if sum != tc.Want {
				t.Errorf("expexted [%d], test got [%d]", tc.Want, sum)
			}
		})
	}
}
