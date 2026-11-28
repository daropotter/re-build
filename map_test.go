package main

import "testing"

func TestParseDemoMap(t *testing.T) {
	m, err := ParseMap(demoRows)
	if err != nil {
		t.Fatalf("ParseMap(demoRows) error: %v", err)
	}
	if m.W != 16 || m.H != 10 {
		t.Fatalf("size = %dx%d, want 16x10", m.W, m.H)
	}
	if m.SpawnX != 2.5 || m.SpawnY != 4.5 {
		t.Fatalf("spawn = (%.1f, %.1f), want (2.5, 4.5)", m.SpawnX, m.SpawnY)
	}
}

func TestIsWall(t *testing.T) {
	m, err := ParseMap(demoRows)
	if err != nil {
		t.Fatal(err)
	}
	if !m.IsWall(0, 0) {
		t.Error("corner (0,0) should be a wall")
	}
	if m.IsWall(1, 1) {
		t.Error("(1,1) should be floor")
	}
	if !m.IsWall(3, 2) {
		t.Error("(3,2) should be a wall (inside the block)")
	}
	if !m.IsWall(-1, 5) || !m.IsWall(5, 99) {
		t.Error("tiles outside the map should count as walls")
	}
}

func TestParseMapRejectsBadInput(t *testing.T) {
	cases := map[string][]string{
		"no rows":        {},
		"ragged rows":    {"###", "#P"},
		"no spawn":       {"###", "#.#", "###"},
		"two spawns":     {"#PP#"},
		"unknown symbol": {"#X.P#"},
	}
	for name, rows := range cases {
		if _, err := ParseMap(rows); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
