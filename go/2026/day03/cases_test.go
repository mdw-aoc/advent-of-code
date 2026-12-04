package main

import "strings"

type testCase struct {
	Input         []string
	ExpectedCount int
}

var testCases = []testCase{
	{
		Input: strings.Fields(`
#...#
.....
.....
.....
#...#
		`),
		ExpectedCount: 1,
	},
	{
		Input: strings.Fields(`
.#..#
.....
.....
.#..#
.....
		`),
		ExpectedCount: 1,
	},
	{
		Input: strings.Fields(`
.....
.....
.##..
.##..
.....
		`),
		ExpectedCount: 1,
	},
	{
		Input: strings.Fields(`
#.###
.##.#
##.##
.#.#.
.##.#
		`),
		ExpectedCount: 1,
	},
	{
		Input: strings.Fields(`
#..#
.##.
.##.
#..#
		`),
		ExpectedCount: 2,
	},
	{
		Input: strings.Fields(`
#...#
.....
..#.#
.....
#.#.#
		`),
		ExpectedCount: 2,
	},
	{
		Input: strings.Fields(`
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
		`),
		ExpectedCount: 2,
	},
	{
		Input: strings.Fields(`
.##..
.##.#
.....
#.##.
..##.
		`),
		ExpectedCount: 2,
	},
	{
		Input: strings.Fields(`
#.#.#
.....
#.#.#
.....
#.#.#
		`),
		ExpectedCount: 5,
	},
	{
		Input: strings.Fields(`
#####
#####
#####
#####
#####
		`),
		ExpectedCount: 30,
	},
}
