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
	for i, test := range testCases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			squares := gatherSquares(test.Input)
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
	squares := gatherSquares(strings.Fields(string(rawInput)))
	if len(squares) != 316 {
		t.Error(len(squares), 316)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func gatherSquares(input []string) []string {
	all := allTrees(input)
	set := NewSet(all)
	found := make(map[string]struct{})
	for _, corner1 := range all {
		for corner2 := range NewSet(filterRow(all, corner1)) {
			length := abs(corner1.Col - corner2.Col)
			bottomRow := corner1.Row + length
			corner3 := Point{Row: bottomRow, Col: corner1.Col}
			corner4 := Point{Row: bottomRow, Col: corner2.Col}
			_, ok3 := set[corner3]
			_, ok4 := set[corner4]
			if ok3 && ok4 {
				cornerSet := NewSet([]Point{
					corner1,
					corner2,
					corner3,
					corner4,
				})
				corners := []string{
					corner1.String(),
					corner2.String(),
					corner3.String(),
					corner4.String(),
				}
				if len(cornerSet) != 4 {
					panic(fmt.Sprint(corners))
				}
				slices.Sort(corners)
				square := strings.Join(corners, "|")
				if _, alreadyFound := found[square]; !alreadyFound {
					found[square] = struct{}{}
				}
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

func NewSet(from []Point) Set {
	result := make(Set)
	for _, f := range from {
		result[f] = struct{}{}
	}
	return result
}

func allTrees(input []string) (results []Point) {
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

func filterCol(all []Point, of Point) (results []Point) {
	for _, a := range all {
		if a == of {
			continue
		}
		if a.Col == of.Col {
			results = append(results, a)
		}
	}
	return results
}
