package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
)

func read(r io.Reader) string {

	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanLines)

	var buf bytes.Buffer

	for sc.Scan() {
		buf.Write(sc.Bytes())
	}

	if err := sc.Err(); err != nil {
		panic(err)
	}

	return buf.String()
}

func splitToChunks(barcode string, patLen int) []string {

	chunkCount := int(math.Ceil(float64(len(barcode)) / float64(patLen)))
	padding := chunkCount*patLen - len(barcode)
	// fmt.Printf("chunk count: %d, required padding: %d\n", chunkCount, padding)

	barcode = barcode + strings.Repeat("?", padding)

	chunks := make([]string, 0, chunkCount)

	for i := 0; i < len(barcode); i += patLen {

		// assuming barcode is ASCII
		chunk := barcode[i : i+patLen]

		chunks = append(chunks, chunk)
	}

	return chunks
}

func chunksEqual(chunks []string) bool {

	chunkSize := len(chunks[0])

	for pos := range chunkSize {

		// for each position, we allow only one unique letter (plus '?') across chunks.
		// two and more different letters for each position mean the chunks
		// are not the equal.

		// collect lettters standing in this position from each chunk
		seen := make(map[byte]struct{})
		for _, chunk := range chunks {
			letter := chunk[pos]
			if letter == '?' {
				continue
			}
			seen[letter] = struct{}{}
		}

		if len(slices.Collect(maps.Keys(seen))) > 1 {
			return false
		}

	}

	return true
}

func checkPatLen(barcode string, patLen int) bool {
	// fmt.Printf("Checking len=%d\n", patLen)

	chunks := splitToChunks(barcode, patLen)

	// fmt.Printf("chunks=%v\n", chunks)

	return chunksEqual(chunks)
}

func minPatLen(barcode string) int {

	for patLen := 1; patLen < len(barcode); patLen++ {

		if checkPatLen(barcode, patLen) {
			return patLen
		}
	}
	return len(barcode)
}

func main() {
	barcode := read(os.Stdin)

	minLen := minPatLen(barcode)

	fmt.Println(minLen)
}
