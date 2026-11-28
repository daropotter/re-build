package main

import "fmt"

// Map is a grid of tiles. A wall is any tile marked '#'; everything else is
// floor. The map is stored as text rows, so it is easy to read and to edit.
type Map struct {
	W, H           int
	SpawnX, SpawnY float64 // center of the 'P' tile, in tile units
	walls          []bool
}

// demoRows is a small hard-coded level. 'P' marks where the player spawns.
var demoRows = []string{
	"################",
	"#..............#",
	"#..#####.......#",
	"#..#...#.......#",
	"#.P#...#.......#",
	"#..#...#####...#",
	"#..............#",
	"#.........#....#",
	"#.........#....#",
	"################",
}

// ParseMap builds a Map from text rows. All rows must have the same length
// and there must be exactly one spawn 'P'.
func ParseMap(rows []string) (*Map, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("map has no rows")
	}
	w := len(rows[0])
	m := &Map{W: w, H: len(rows), walls: make([]bool, w*len(rows))}

	spawns := 0
	for y, row := range rows {
		if len(row) != w {
			return nil, fmt.Errorf("row %d has length %d, want %d", y, len(row), w)
		}
		for x, ch := range row {
			switch ch {
			case '#':
				m.walls[y*w+x] = true
			case 'P':
				m.SpawnX = float64(x) + 0.5
				m.SpawnY = float64(y) + 0.5
				spawns++
			case '.':
			default:
				return nil, fmt.Errorf("unknown tile %q at (%d,%d)", ch, x, y)
			}
		}
	}
	if spawns != 1 {
		return nil, fmt.Errorf("map needs exactly one 'P' spawn, found %d", spawns)
	}
	return m, nil
}

// IsWall reports whether the tile at (x, y) is a wall. Anything outside the
// map counts as a wall, so rays and collisions never run off the edge.
func (m *Map) IsWall(x, y int) bool {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return true
	}
	return m.walls[y*m.W+x]
}
