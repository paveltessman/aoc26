package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func read(r io.Reader) [][]rune {

	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanLines)

	data := make([][]rune, 0)

	for sc.Scan() {
		line := sc.Text()
		data = append(data, []rune(line))
	}

	if err := sc.Err(); err != nil {
		panic(err)
	}

	return data
}

func validSquare(topLeftX, topLeftY, offsetRight, offsetDown int, data [][]rune) bool {
	if data[topLeftX][topLeftY] == '.' {
		return false
	}

	if topLeftX+offsetRight >= len(data[0]) {
		return false
	}

	if topLeftX-offsetDown < 0 {
		return false
	}

	if topLeftY+offsetRight+offsetDown >= len(data) {
		return false
	}

	if data[topLeftX+offsetRight][topLeftY+offsetDown] == '.' {
		return false
	}

	if data[topLeftX+offsetRight-offsetDown][topLeftY+offsetRight+offsetDown] == '.' {
		return false
	}

	if data[topLeftX-offsetDown][topLeftY+offsetRight] == '.' {
		return false
	}

	return true
}

func countSquares(x, y int, data [][]rune) int {

	if x == len(data[0])-1 {
		return 0
	}

	if data[x][y] == '.' {
		return 0
	}

	count := 0
	for offsetRight := 1; x+offsetRight < len(data[0]); offsetRight++ {
		for offsetDown := 0; y+offsetDown < len(data[0]); offsetDown++ {
			if !validSquare(x, y, offsetRight, offsetDown, data) {
				continue
			}
			count++
		}
	}

	return count
}

func countAll(data [][]rune) int {
	count := 0

	for i := 0; i < len(data[0]); i++ {
		for j := 0; j < len(data); j++ {
			count += countSquares(i, j, data)
		}
	}

	return count
}

func main() {
	data := read(os.Stdin)
	count := countAll(data)
	fmt.Println(count)
}
