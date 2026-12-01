package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

type ID struct {
	value string
	count int
}

func (id *ID) int() int {
	val, err := strconv.Atoi(id.value)
	if err != nil {
		panic(err)
	}
	return val
}

func read(r io.Reader, ch chan<- string) {
	sc := bufio.NewScanner(r)

	for sc.Scan() {
		ch <- sc.Text()
	}

	close(ch)

	if err := sc.Err(); err != nil {
		panic(err)
	}
}

func count(ch <-chan string) []ID {
	m := make(map[string]int)

	for id := range ch {
		m[id]++
	}

	result := make([]ID, 0, len(m))
	for id, count := range m {
		result = append(result, ID{id, count})
	}

	return result
}

func top3_mult(ids []ID) (int, int) {

	sortFunc := func(a ID, b ID) int { return a.count - b.count }

	slices.SortFunc(ids, sortFunc)

	mostCommon := ids[len(ids)-1].int() * ids[len(ids)-2].int() * ids[len(ids)-3].int()
	leastCommon := ids[0].int() * ids[1].int() * ids[2].int()

	return mostCommon, leastCommon
}

func main() {

	ch := make(chan string)

	go read(os.Stdin, ch)

	ids := count(ch)

	mostCommon, leastCommon := top3_mult(ids)

	fmt.Println(mostCommon)
	fmt.Println(leastCommon)
}
