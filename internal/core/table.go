package core

import "math"

type Table struct {
	Rows *Row
}

type Row struct {
	Y     float64
	Below *Row
	Cells *Cell
}

type Cell struct {
	Next     *Cell
	Position Vector2
}

func (t *Table) GetRow(y float64) *Row {
	if t.Rows == nil {
		return nil
	}
	r := t.Rows
	for {
		if r.Y == y {
			return r
		} else {
			if r.Below != nil {
				r = r.Below
			} else {
				return nil
			}
		}
	}
}

func (r *Row) GetCell(x float64) *Cell {
	if r.Cells == nil {
		return nil
	}

	c := r.Cells
	for {
		if c.Position.X == x {
			return c
		} else {
			if c.Next != nil {
				c = c.Next
			} else {
				return nil
			}
		}
	}
}

func (t *Table) Count() int {
	if t.Rows == nil {
		return 0
	}

	i := 1
	point := t.Rows
	for point.Below != nil {
		point = point.Below
		i += 1
	}
	return i
}

func (t *Row) Count() int {
	if t.Cells == nil {
		return 0
	}

	i := 1
	point := t.Cells
	for point.Next != nil {
		point = point.Next
		i += 1
	}
	return i
}

type Distance struct {
	Angle    float64
	Distance float64
	Cords    Vector2
}

func (c *Cell) DistanceFrom(c2 *Cell) *Distance {

	d := Distance{}

	var dd float64
	x := math.Abs(float64(c.Position.X - c2.Position.X))
	y := math.Abs(float64(c.Position.Y - c2.Position.Y))

	dd = math.Sqrt(math.Pow(x, 2) + math.Pow(y, 2))

	a := math.Acos(x / dd)

	d.Distance = dd
	d.Angle = a
	d.Cords = Vector2{
		Y: math.Round(dd * math.Cos(a)),
		X: math.Round(dd * math.Sin(a)),
	}

	return &d
}
