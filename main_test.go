package main

import (
	"reflect"
	"testing"
)

func TestStillLife(t *testing.T) {
	g, _ := parse("....\n.##.\n.##.\n....")
	r, e := simulate(g, 1000000, false)
	if e != nil || r.Population != 4 || r.DetectedPeriod != 1 || r.EvaluatedSteps > 2 {
		t.Fatal(r, e)
	}
}
func TestBlinker(t *testing.T) {
	g, _ := parse(".....\n.....\n.###.\n.....\n.....")
	r, e := simulate(g, 1000000, false)
	if e != nil || r.DetectedPeriod != 2 || !reflect.DeepEqual(r.Grid, rows(g)) {
		t.Fatal(r, e)
	}
}
func TestWrappedEdges(t *testing.T) {
	g, _ := parse("#.#\n...\n#..")
	if next(g, false)[2][2] || !next(g, true)[2][2] {
		t.Fatal("wrong edge handling")
	}
}
func TestInvalidGrid(t *testing.T) {
	for _, s := range []string{"##", "...\n..\n...", "...\n.x.\n..."} {
		if _, e := parse(s); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
