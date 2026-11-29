package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Vec2 is a point on the floor plane, in tile units.
type Vec2 struct {
	X, Y float64
}

// Sector is one convex room. Edge i runs from Verts[i] to Verts[i+1], and the
// last edge wraps back to Verts[0]. Portals maps an edge index to the index of
// the sector behind it. Edges without a portal are solid walls.
type Sector struct {
	Floor, Ceil float64
	Verts       []Vec2
	Portals     map[int]int
}

// IsConvex reports whether the polygon turns the same way at every vertex.
// Collinear vertices are allowed; a polygon that turns both ways is not convex.
func (s *Sector) IsConvex() bool {
	n := len(s.Verts)
	if n < 3 {
		return false
	}
	turn := 0
	for i := 0; i < n; i++ {
		a := s.Verts[i]
		b := s.Verts[(i+1)%n]
		c := s.Verts[(i+2)%n]
		cross := (b.X-a.X)*(c.Y-b.Y) - (b.Y-a.Y)*(c.X-b.X)
		if cross == 0 {
			continue
		}
		dir := 1
		if cross < 0 {
			dir = -1
		}
		if turn == 0 {
			turn = dir
		} else if dir != turn {
			return false
		}
	}
	return turn != 0
}

// ParseSectors reads sectors from text. Each sector looks like this:
//
//	sector
//	floor 0
//	ceil 120
//	vertex 0 0
//	vertex 8 0
//	vertex 8 6
//	vertex 0 6
//	portal 1 2   # edge 1 (vertex 1 to vertex 2) leads to sector 2
//	end
//
// Blank lines and text after '#' are ignored. Sector indexes are the order in
// which sectors appear in the text.
func ParseSectors(text string) ([]*Sector, error) {
	var sectors []*Sector
	var cur *Sector
	for lineNo, raw := range strings.Split(text, "\n") {
		line := raw
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		fail := func(format string, args ...any) error {
			return fmt.Errorf("line %d: %s", lineNo+1, fmt.Sprintf(format, args...))
		}

		switch fields[0] {
		case "sector":
			if cur != nil {
				return nil, fail("sector starts before the previous one ended")
			}
			cur = &Sector{Portals: map[int]int{}}

		case "floor", "ceil":
			if cur == nil {
				return nil, fail("%s outside a sector", fields[0])
			}
			if len(fields) != 2 {
				return nil, fail("%s takes one number", fields[0])
			}
			v, err := strconv.ParseFloat(fields[1], 64)
			if err != nil {
				return nil, fail("bad number %q", fields[1])
			}
			if fields[0] == "floor" {
				cur.Floor = v
			} else {
				cur.Ceil = v
			}

		case "vertex":
			if cur == nil {
				return nil, fail("vertex outside a sector")
			}
			if len(fields) != 3 {
				return nil, fail("vertex takes two numbers")
			}
			x, errX := strconv.ParseFloat(fields[1], 64)
			y, errY := strconv.ParseFloat(fields[2], 64)
			if errX != nil || errY != nil {
				return nil, fail("bad vertex %q %q", fields[1], fields[2])
			}
			cur.Verts = append(cur.Verts, Vec2{X: x, Y: y})

		case "portal":
			if cur == nil {
				return nil, fail("portal outside a sector")
			}
			if len(fields) != 3 {
				return nil, fail("portal takes an edge index and a sector index")
			}
			edge, errE := strconv.Atoi(fields[1])
			target, errT := strconv.Atoi(fields[2])
			if errE != nil || errT != nil {
				return nil, fail("bad portal %q %q", fields[1], fields[2])
			}
			if _, dup := cur.Portals[edge]; dup {
				return nil, fail("edge %d already has a portal", edge)
			}
			cur.Portals[edge] = target

		case "end":
			if cur == nil {
				return nil, fail("end without a sector")
			}
			if len(cur.Verts) < 3 {
				return nil, fail("sector needs at least 3 vertices")
			}
			if !cur.IsConvex() {
				return nil, fail("sector is not convex")
			}
			if cur.Ceil <= cur.Floor {
				return nil, fail("ceil must be above floor")
			}
			for edge := range cur.Portals {
				if edge < 0 || edge >= len(cur.Verts) {
					return nil, fail("portal edge %d is out of range", edge)
				}
			}
			sectors = append(sectors, cur)
			cur = nil

		default:
			return nil, fail("unknown keyword %q", fields[0])
		}
	}
	if cur != nil {
		return nil, fmt.Errorf("sector is not closed with end")
	}

	// Portal targets can only be checked once every sector is known.
	for i, s := range sectors {
		for edge, target := range s.Portals {
			if target < 0 || target >= len(sectors) {
				return nil, fmt.Errorf("sector %d: edge %d leads to missing sector %d", i, edge, target)
			}
		}
	}
	return sectors, nil
}
