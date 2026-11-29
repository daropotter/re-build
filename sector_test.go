package main

import "testing"

const twoRooms = `
# Two squares side by side. Edge 1 of room 0 opens into room 1.
sector
floor 0
ceil 120
vertex 0 0
vertex 4 0
vertex 4 4
vertex 0 4
portal 1 1
end

sector
floor 0
ceil 80
vertex 4 0
vertex 8 0
vertex 8 4
vertex 4 4
portal 3 0
end
`

func TestParseSectorsReadsRoomsAndPortals(t *testing.T) {
	sectors, err := ParseSectors(twoRooms)
	if err != nil {
		t.Fatal(err)
	}
	if len(sectors) != 2 {
		t.Fatalf("got %d sectors, want 2", len(sectors))
	}
	if got := len(sectors[0].Verts); got != 4 {
		t.Fatalf("sector 0 has %d vertices, want 4", got)
	}
	if sectors[1].Ceil != 80 {
		t.Fatalf("sector 1 ceil = %v, want 80", sectors[1].Ceil)
	}
	if sectors[0].Portals[1] != 1 {
		t.Fatalf("sector 0 edge 1 leads to %d, want 1", sectors[0].Portals[1])
	}
	if sectors[1].Portals[3] != 0 {
		t.Fatalf("sector 1 edge 3 leads to %d, want 0", sectors[1].Portals[3])
	}
}

func TestParseSectorsRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"concave room": `
sector
floor 0
ceil 10
vertex 0 0
vertex 4 0
vertex 1 1
vertex 0 4
end`,
		"missing end": `
sector
floor 0
ceil 10
vertex 0 0
vertex 4 0
vertex 4 4`,
		"too few vertices": `
sector
floor 0
ceil 10
vertex 0 0
vertex 4 0
end`,
		"portal to missing sector": `
sector
floor 0
ceil 10
vertex 0 0
vertex 4 0
vertex 4 4
portal 0 7
end`,
		"portal edge out of range": `
sector
floor 0
ceil 10
vertex 0 0
vertex 4 0
vertex 4 4
portal 5 0
end`,
		"ceil not above floor": `
sector
floor 10
ceil 10
vertex 0 0
vertex 4 0
vertex 4 4
end`,
		"unknown keyword": `
sector
wall 0 0
end`,
		"vertex outside sector": `vertex 0 0`,
	}
	for name, text := range cases {
		if _, err := ParseSectors(text); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestIsConvexAcceptsTriangleAndRejectsDart(t *testing.T) {
	tri := &Sector{Verts: []Vec2{{0, 0}, {4, 0}, {0, 4}}}
	if !tri.IsConvex() {
		t.Fatal("triangle reported as not convex")
	}
	// An arrowhead with one vertex pushed inward.
	dart := &Sector{Verts: []Vec2{{0, 0}, {4, 0}, {2, 1}, {0, 4}}}
	if dart.IsConvex() {
		t.Fatal("dart reported as convex")
	}
}
