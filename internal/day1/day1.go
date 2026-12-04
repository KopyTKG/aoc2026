package day1

import (
	"strconv"

	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/kopytkg/golog/v2"
)

func Day1() error {
	file := core.NewFile("internal/day1/data.txt")
	err := file.ReadAll()
	if err != nil {
		return err
	}

	s1, err := Star1(file)
	if err != nil {
		return err
	}

	s2, err := Star2(file)
	if err != nil {
		return err
	}

	golog.Successf("Day1 s1 = [%d]", s1)
	golog.Successf("Day1 s2 = [%d]", s2)

	return nil
}

func Star1(file *core.File) (int, error) {
	hmap, err := GetHashMap(file)
	TruncateMapMax(hmap)
	sum, err := Sum(hmap)
	if err != nil {
		return -1, err
	}
	return sum, nil
}

func Star2(file *core.File) (int, error) {
	hmap, err := GetHashMap(file)
	TruncateMapMin(hmap)
	sum, err := Sum(hmap)
	if err != nil {
		return -1, err
	}
	return sum, nil
}

func GetHashMap(file *core.File) (*map[string]int, error) {
	hashmap := map[string]int{}
	for _, l := range file.Lines {
		v, ok := hashmap[l]
		if ok {
			hashmap[l] = v + 1
		} else {
			hashmap[l] = 1
		}

	}

	return &hashmap, nil
}

func TruncateMapMin(hmap *map[string]int) {
	maximum := -1
	for k := range *hmap {
		if (*hmap)[k] > maximum {
			maximum = (*hmap)[k]
		}
	}
	for len(*hmap) > 3 {
		tbd := []string{}
		for k := range *hmap {
			if (*hmap)[k] == maximum {
				tbd = append(tbd, k)
			}
		}
		for _, item := range tbd {
			delete(*hmap, item)
		}
		maximum = maximum - 1
	}
}

func TruncateMapMax(hmap *map[string]int) {
	filter := 1
	for len(*hmap) > 3 {
		tbd := []string{}
		for k := range *hmap {
			if (*hmap)[k] <= filter {
				tbd = append(tbd, k)
			}
		}
		for _, item := range tbd {
			delete(*hmap, item)
		}
		filter = filter + 1
	}
}

func Sum(hmap *map[string]int) (int, error) {
	s := 1
	for k := range *hmap {
		i, err := strconv.Atoi(k)
		if err != nil {
			return -1, err
		}
		s = s * i
	}

	return s, nil
}
