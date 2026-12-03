package main

import (
	"os"
	"testing"
)

type Ring struct {
	content string
	cursor  int
}

func (this *Ring) walk(path string) (distance int) {
	for _, c := range path {
		distance += this.Advance(c)
	}
	return distance
}
func (this *Ring) Advance(to rune) (distance int) {
	for {
		this.cursor++
		distance++
		if rune(this.content[this.cursor%len(this.content)]) == to {
			break
		}
	}
	return distance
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
			actual := ring.walk(input)
			if actual != expected {
				t.Errorf("got [%v] want [%v]", actual, expected)
			}
		})
	}
}
