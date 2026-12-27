package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
)

const wildcard = '?'

func read(r io.Reader, ch chan<- string) {

	sc := bufio.NewScanner(r)

	for sc.Scan() {
		line := sc.Text()
		ch <- line
	}

	close(ch)

	if err := sc.Err(); err != nil {
		panic(err)
	}
}

func extractAlphabet(barcode string) []rune {
	seen := make(map[rune]struct{})

	for _, char := range barcode {

		if char == wildcard {
			continue
		}

		if _, ok := seen[char]; ok {
			continue
		}
		seen[char] = struct{}{}
	}

	alphabet := slices.Collect(maps.Keys(seen))

	if len(alphabet) == 0 {
		alphabet = []rune{'r'}
	}

	return alphabet
}

func generateAllPossibleBarcodes(barcode string, alphabet []rune) []string {

	if strings.Count(barcode, string(wildcard)) == 0 {
		return []string{barcode}
	}

	result := make([]string, 0)

	for _, char := range alphabet {
		variant := strings.Replace(barcode, string(wildcard), string(char), 1)
		result = append(result, generateAllPossibleBarcodes(variant, alphabet)...)
	}

	return result
}

func findMinPatternLen(barcode string) int {

	for i := 1; i < len(barcode)+1; i++ {
		tape := strings.Repeat(barcode[:i], (len(barcode)/i)+1)

		if strings.Contains(tape, barcode) {
			return i
		}
	}

	return len(barcode)
}

func handle(barcode string) int {

	allPossible := generateAllPossibleBarcodes(barcode, extractAlphabet(barcode))

	results := make(chan int, len(allPossible))

	var wg sync.WaitGroup
	for _, variant := range allPossible {
		wg.Go(func() {
			results <- findMinPatternLen(variant)
		})
	}

	wg.Wait()
	close(results)

	min := len(barcode)
	for val := range results {
		if val < min {
			min = val
		}
	}
	fmt.Printf("%s: %d\n", barcode, min)
	return min
}

func count(inputStream <-chan string, result chan<- int) {
	results := make(chan int)

	go func() {
		sum := 0
		for val := range results {
			sum = sum + val
		}
		result <- sum
	}()

	var wg sync.WaitGroup
	for barcode := range inputStream {
		wg.Go(func() {
			minLen := handle(barcode)
			results <- minLen
		})
	}
	wg.Wait()
	close(results)
}

func main() {
	inputStream := make(chan string)
	result := make(chan int)

	go read(os.Stdin, inputStream)
	go count(inputStream, result)

	fmt.Println(<-result)

}
