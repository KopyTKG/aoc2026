package day3

import (
	"github.com/KopyTKG/aoc2026/internal/core"
	"github.com/kopytkg/golog/v2"
)

func Day3() error {
	file := core.NewFile("internal/day3/data.txt")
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

	golog.Successf("Day3 s1 = [%d]", s1)
	golog.Successf("Day3 s2 = [%d]", s2)

	return nil
}

func Star1(file *core.File) (int, error) {
	table := core.Table{}

	for y, l := range file.Lines {
		row := core.Row{Y: float64(y)}
		for x, c := range l {
			item := core.Cell{}
			if c == 35 {
				item.Position = core.Vector2{X: float64(x), Y: float64(y)}
				if row.Cells != nil {
					k := row.Cells
					for k.Next != nil {
						k = k.Next
					}
					k.Next = &item
				} else {
					row.Cells = &item
				}
			}
		}
		if row.Cells == nil {
			continue
		}

		if table.Rows != nil {
			k := table.Rows
			for k.Below != nil {
				k = k.Below
			}
			k.Below = &row

		} else {
			table.Rows = &row
		}
	}

	row := table.Rows
	count := 0
	// move index lower in rows
	for row != nil {
		sqr := row.Cells
		// move index deeper in specific row
		for sqr != nil {
			cell := sqr.Next
			// validate square against index and target cell
			for cell != nil {
				dist := sqr.DistanceFrom(cell)
				targetRow := table.GetRow(sqr.Position.Y + dist.Distance)
				if targetRow != nil {
					bl := targetRow.GetCell(sqr.Position.X)
					br := targetRow.GetCell(cell.Position.X)
					if br != nil && bl != nil {
						count += 1
					}
				}
				cell = cell.Next
			}
			sqr = sqr.Next
		}
		row = row.Below
	}

	return count, nil
}

func Star2(file *core.File) (int, error) {
	table := core.Table{}

	for y, l := range file.Lines {
		row := core.Row{Y: float64(y)}
		for x, c := range l {
			item := core.Cell{}
			if c == 35 {
				item.Position = core.Vector2{X: float64(x), Y: float64(y)}
				if row.Cells != nil {
					k := row.Cells
					for k.Next != nil {
						k = k.Next
					}
					k.Next = &item
				} else {
					row.Cells = &item
				}
			}
		}
		if row.Cells == nil {
			continue
		}

		if table.Rows != nil {
			k := table.Rows
			for k.Below != nil {
				k = k.Below
			}
			k.Below = &row

		} else {
			table.Rows = &row
		}
	}

	row := table.Rows
	count := 0
	// move index lower in rows
	for row != nil {
		sqr := row.Cells
		// move index deeper in specific row
		for sqr != nil {
			cellRow := row
			// target cell can be anywhere lower then index
			for cellRow != nil {
				cell := cellRow.Cells
				// validate square against index and target cell
				for cell != nil {
					if cell == sqr {
						cell = cell.Next
						continue
					}
					if cell.Position.X <= sqr.Position.X {
						cell = cell.Next
						continue
					}
					dist := sqr.DistanceFrom(cell)
					blRow := table.GetRow(sqr.Position.Y + dist.Cords.Y)
					brRow := table.GetRow(cell.Position.Y + dist.Cords.Y)
					if blRow != nil && brRow != nil {
						bl := blRow.GetCell(sqr.Position.X - dist.Cords.X)
						br := brRow.GetCell(cell.Position.X - dist.Cords.X)
						if br != nil && bl != nil {
							count += 1
						}
					}
					cell = cell.Next
				}
				cellRow = cellRow.Below
			}
			sqr = sqr.Next
		}
		row = row.Below
	}

	return count, nil
}
