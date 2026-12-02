package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
)

const modulo = 6

var valMap = map[string]int{
	"r": 6,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func toInt(s string) int {
	val, ok := valMap[s]
	if !ok {
		panic(fmt.Errorf("Unexpected char: %s", s))
	}
	return val
}

func readFull(r io.Reader) []string {
	data := make([]string, 0)

	readFunc := func(char string) {
		data = append(data, char)
	}

	readByChar(r, readFunc)

	return data
}

func readByChar(r io.Reader, readFunc func(char string)) {
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanRunes)

	for sc.Scan() {
		char := sc.Text()
		if char == "\n" {
			continue
		}

		readFunc(char)
	}

	if err := sc.Err(); err != nil {
		panic(err)
	}
}

func distanceBetween(current, next int) int {

	if current == next {
		return modulo
	}

	d := (modulo - current + next) % modulo
	return d

}

func count(program []string) int {

	sum := 0
	current := modulo

	for _, next := range program {
		sum += distanceBetween(current, toInt(next))
		current = toInt(next)
	}

	return sum
}

func maxPossible(program []string) int {

	sortFunc := func(a, b string) int {
		return toInt(b) - toInt(a)
	}

	rearranged := slices.Clone(program)
	slices.SortFunc(rearranged, sortFunc)

	return count(rearranged)
}

func main() {

	program := readFull(os.Stdin)

	fmt.Printf("initial distance: %d\n", count(program))
	fmt.Printf("max possible: %d\n", maxPossible(program))

}
