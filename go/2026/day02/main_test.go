package main

import (
	"os"
	"testing"
)

type Ring struct {
	content string
	cursor  int
}

func (this *Ring) at() rune {
	return rune(this.content[this.cursor%len(this.content)])
}
func (this *Ring) Walk(path string) (distance int) {
	for _, c := range path {
		distance += this.Advance(c)
	}
	return distance
}
func (this *Ring) Advance(to rune) (distance int) {
	for {
		this.cursor++
		distance++
		if this.at() == to {
			break
		}
	}
	return distance
}

func (this *Ring) peek(to rune) (distance int) {
	at := this.cursor
	for {
		this.cursor++
		distance++
		if this.at() == to {
			break
		}
	}
	this.cursor = at
	return distance
}

func (this *Ring) walkFar(path string) (distance int) {
	inventory := frequencies(path)
	for len(inventory) > 0 {
		longest := 0
		longestKey := rune(0)
		for key := range inventory {
			peek := this.peek(key)
			if peek > longest {
				longest = peek
				longestKey = key
			}
		}
		inventory[longestKey]--
		if inventory[longestKey] == 0 {
			delete(inventory, longestKey)
		}
		distance += this.Advance(longestKey)
	}
	return distance
}

func frequencies(s string) (result map[rune]int) {
	result = make(map[rune]int)
	for _, c := range s {
		result[c]++
	}
	return result
}

func TestPart1(t *testing.T) {
	rawInput, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]int{
		"obbvb":          16,
		"roygbv":         11,
		"vbgyor":         30,
		"vvvvvv":         35,
		string(rawInput): 3672,
	}
	for input, expected := range cases {
		name := input
		if len(name) > 10 {
			name = name[:10] + "..."
		}
		t.Run(name, func(t *testing.T) {
			ring := Ring{content: "roygbv"}
			actual := ring.Walk(input)
			if actual != expected {
				t.Errorf("got [%v] want [%v]", actual, expected)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	rawInput, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	_ = rawInput
	cases := map[string]int{
		"rybryb":             32,
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
		string(rawInput):     5959,
	}
	for input, expected := range cases {
		name := input
		if len(name) > 10 {
			name = name[:10] + "..."
		}
		t.Run(name, func(t *testing.T) {
			ring := Ring{content: "roygbv"}
			actual := ring.walkFar(input)
			if actual != expected {
				t.Errorf("got [%v] want [%v]", actual, expected)
			}
		})
	}

}
