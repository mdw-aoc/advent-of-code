package main

import (
	"bufio"
	"cmp"
	"maps"
	"os"
	"slices"
	"strconv"
	"testing"
)

type Leaderboard[K comparable, V cmp.Ordered] map[K]V

func (this Leaderboard[K, V]) TopN(n int) []K {
	return this.FirstN(n, this.desc)
}
func (this Leaderboard[K, V]) BottomN(n int) []K {
	return this.FirstN(n, this.asc)
}
func (this Leaderboard[K, V]) FirstN(n int, by func(K, K) int) []K {
	return slices.SortedStableFunc(maps.Keys(this),
		by)[:min(n, len(this))]
}
func (this Leaderboard[K, V]) desc(i, j K) int {
	return -cmp.Compare(this[i], this[j])
}
func (this Leaderboard[K, V]) asc(i, j K) int {
	return cmp.Compare(this[i], this[j])
}

func TestPart1Example(t *testing.T) {
	actual := run(t, "sample.txt", false)
	if actual != 186276 {
		t.Errorf("got [%v] want [%v]", actual, 186276)
	}
}
func TestPart1(t *testing.T) {
	actual := run(t, "input.txt", false)
	if actual != 399060480 {
		t.Errorf("got [%v] want [%v]", actual, 399060480)
	}
}
func TestPart2(t *testing.T) {
	actual := run(t, "input.txt", true)
	if actual != 42 {
		t.Errorf("got [%v] want [%v]", actual, 42)
	}
}
func run(t *testing.T, filename string, part2 bool) int {
	file, err := os.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	IDs := make(Leaderboard[int, int])
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			t.Fatal(err)
		}
		IDs[id]++
	}
	err = scanner.Err()
	if err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	by := IDs.desc
	if part2 {
		by = IDs.asc
	}
	ids := IDs.FirstN(3, by)
	product := 1
	for _, id := range ids {
		product *= id
	}
	return product
}
