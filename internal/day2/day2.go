package day2

import (
	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/kopytkg/golog/v2"
)

func ini() *core.Node {
	r := core.Node{Data: 'r'}
	o := core.Node{Data: 'o'}
	y := core.Node{Data: 'y'}
	g := core.Node{Data: 'g'}
	b := core.Node{Data: 'b'}
	v := core.Node{Data: 'v'}

	r.Child = &o
	o.Child = &y
	y.Child = &g
	g.Child = &b
	b.Child = &v
	v.Child = &r

	r.Parent = &v
	o.Parent = &r
	y.Parent = &o
	g.Parent = &y
	b.Parent = &g
	v.Parent = &b

	return &r
}

func Day2() error {
	file := core.NewFile("internal/day2/data.txt")
	err := file.ReadAll()
	if err != nil {
		return err
	}

	s1, err := Star1(file)
	if err != nil {
		return err
	}

	s2, _, err := Star2(file)
	if err != nil {
		return err
	}

	golog.Successf("Day2 s1 = [%d]", s1)
	golog.Successf("Day2 s2 = [%d]", s2)
	return nil
}

func Star1(file *core.File) (int, error) {
	red := ini()
	distance := GetDistance(red, file.Data)
	return distance, nil
}

func Star2(file *core.File) (int, string, error) {
	table := map[rune]int{}

	for _, char := range file.Data {
		v, ok := table[char]
		if char == 10 {
			continue
		}

		if ok {
			table[char] = v + 1
		} else {
			table[char] = 1
		}
	}

	assebled := ""
	p := ini()
	empty := 0
	for {
		for {
			v, _ := table[p.Data]
			if v > 0 {
				assebled = assebled + string(p.Data)
				table[p.Data] = v - 1
			}
			if v == 0 {
				delete(table, p.Data)
				break
			}

		}
		p = p.Parent
		_, ok := table[p.Data]
		if !ok {
			empty = empty + 1
		}

		if empty == 6 {
			break
		}
	}
	p = ini()
	distance := GetDistance(p, assebled)
	return distance, assebled, nil
}

func GetDistance(point *core.Node, data string) int {
	dis := 0
	for _, char := range data {
		if char == 10 {
			break
		}
		d := 0
		for {
			d = d + 1
			point = point.Child
			if point.Data == char {
				break
			}
		}
		dis = dis + d
	}
	return dis
}
