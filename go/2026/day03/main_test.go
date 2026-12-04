package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestPart1Samples(t *testing.T) {
	for i, test := range part1TestCases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			squares := gatherStandingSquares(test.Input)
			if len(squares) != test.ExpectedCount {
				t.Error(len(squares), test.ExpectedCount)
				t.Error("\n" + strings.Join(test.Input, "\n"))
				t.Error(squares)
			}
		})
	}
}
func TestPart1(t *testing.T) {
	rawInput, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	squares := gatherStandingSquares(strings.Fields(string(rawInput)))
	if len(squares) != 316 {
		t.Error(len(squares), 316)
	}
}
func TestPart2Samples(t *testing.T) {
	for i, test := range part2TestCases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			squares := gatherAllSquares(test.Input)
			if len(squares) != test.ExpectedCount {
				t.Error(len(squares), test.ExpectedCount)
				t.Error("\n" + strings.Join(test.Input, "\n"))
				t.Error(squares)
			}
		})
	}
}
func TestPart2(t *testing.T) {
	rawInput, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	squares := gatherAllSquares(strings.Fields(string(rawInput)))
	if len(squares) != 1273 {
		t.Error(len(squares), 1273)
	}
}

// gatherStandingSquares only finds squares that sit flat
func gatherStandingSquares(input []string) []string {
	all := allCorners(input)
	set := NewSet(all...)
	found := make(map[string]struct{})
	for _, corner1 := range all {
		for corner2 := range NewSet(filterRow(all, corner1)...) {
			square := newSquare(corner1, corner2)
			if !square.isValid(set) {
				continue
			}
			s := square.String()
			if _, alreadyFound := found[s]; !alreadyFound {
				found[s] = struct{}{}
			}
		}
	}
	return slices.Collect(maps.Keys(found))
}

// gatherAllSquares finds all squares, regardless of thier orientation
func gatherAllSquares(input []string) []string {
	all := allCorners(input)
	set := NewSet(all...)
	found := make(map[string]struct{})
	for a := 0; a < len(all); a++ {
		for b := a + 1; b < len(all); b++ {
			square := newSquare(all[a], all[b])
			if !square.isValid(set) {
				continue
			}
			s := square.String()
			if _, alreadyFound := found[s]; !alreadyFound {
				found[s] = struct{}{}
			}
		}
	}
	return slices.Collect(maps.Keys(found))
}

type Point struct {
	Row int
	Col int
}

func (this Point) String() string {
	return fmt.Sprintf("(%d,%d)", this.Row, this.Col)
}

type Set map[Point]struct{}

func NewSet(from ...Point) Set {
	result := make(Set)
	for _, f := range from {
		result[f] = struct{}{}
	}
	return result
}

func (this Set) Contains(p Point) bool {
	_, result := this[p]
	return result
}

func allCorners(input []string) (results []Point) {
	for row, chars := range input {
		for col, char := range chars {
			if char == '#' {
				results = append(results, Point{Row: row, Col: col})
			}
		}
	}
	return results
}

func filterRow(all []Point, of Point) (results []Point) {
	for _, a := range all {
		if a == of {
			continue
		}
		if a.Row == of.Row {
			results = append(results, a)
		}
	}
	return results
}

////////////////////////////////////////////////////////////////

type Square struct {
	a, b, c, d Point
}

func (this Square) String() string {
	all := []string{
		this.a.String(),
		this.b.String(),
		this.c.String(),
		this.d.String(),
	}
	slices.Sort(all)
	return strings.Join(all, " ")
}
func (this Square) isValid(field Set) bool {
	return field.Contains(this.a) &&
		field.Contains(this.b) &&
		field.Contains(this.c) &&
		field.Contains(this.d) &&
		4 == len(NewSet(this.a, this.b, this.c, this.d))
}
func newSquare(a, b Point) (result Square) {
	result.a = a
	result.b = b
	colDiff := a.Col - b.Col
	rowDiff := a.Row - b.Row
	result.c.Row = b.Row + colDiff
	result.c.Col = b.Col - rowDiff
	result.d.Row = a.Row + colDiff
	result.d.Col = a.Col - rowDiff
	return result
}
