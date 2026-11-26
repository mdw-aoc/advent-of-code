package day09

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const sampleInput = "2333133121414131402"

func TestPart1(t *testing.T) {
	answer := checksum(defrag(parseDrive(readInput("input.txt"))))
	if answer != 6307275788409 {
		t.Errorf("\nGot:  %v\nWant: %v", answer, 6307275788409)
	}
}

func readInput(filename string) string {
	content, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(content))
}

func TestPart1Sample(t *testing.T) {
	sparse := parseDrive(sampleInput)
	expectedSparse := Drive{
		0, 0,
		-1, -1, -1,
		1, 1, 1,
		-1, -1, -1,
		2,
		-1, -1, -1,
		3, 3, 3,
		-1,
		4, 4,
		-1,
		5, 5, 5, 5,
		-1,
		6, 6, 6, 6,
		-1,
		7, 7, 7,
		-1,
		8, 8, 8, 8,
		9, 9,
	}
	if !slices.Equal(sparse, expectedSparse) {
		t.Errorf("Got %v, expected %v", sparse, expectedSparse)
	}
	compact := defrag(sparse)
	expectedCompact := Drive{
		0, 0, 9, 9, 8, 1, 1, 1, 8, 8, 8, 2, 7, 7, 7, 3, 3, 3, 6, 4, 4, 6, 5, 5, 5, 5, 6, 6,
	}
	if !slices.Equal(compact, expectedCompact) {
		t.Errorf("\nGot:  %v\nWant: %v", compact, expectedCompact)
	}
	answer := checksum(compact)
	if answer != 1928 {
		t.Errorf("\nGot:  %v\nWant: %v", answer, 1928)
	}
}

type Drive []int

func parseDrive(input string) (result Drive) {
	length := 0
	for _, c := range input {
		length += int(c - '0')
	}
	fileID := 0
	result = make(Drive, 0, length)
	for i, c := range input {
		digit := int(c - '0')
		if i%2 == 0 {
			for range digit {
				result = append(result, fileID)
			}
			fileID++
		} else {
			for range digit {
				result = append(result, -1)
			}
		}
	}
	return result
}

func defrag(sparse Drive) (result Drive) {
	result = make(Drive, 0, len(sparse))
	for i := range len(sparse) {
		if sparse[i] >= 0 {
			result = append(result, sparse[i])
		} else {
			c := lastFileBlockIndex(sparse)
			if i >= c {
				break
			}
			result = append(result, sparse[c])
			sparse[c] = -1
		}
	}
	return result
}

func lastFileBlockIndex(sparse Drive) int {
	for i, s := range slices.Backward(sparse) {
		if s >= 0 {
			return i
		}
	}
	panic("unreachable")
}

func checksum(compact Drive) (result int) {
	for i, c := range compact {
		result += i * c
	}
	return result
}
