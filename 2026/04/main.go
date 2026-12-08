package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/jasontconnell/advent/common"
)

type input = []string
type output = int

const WAYPOINTS string = "roygbv"

type state struct {
	steps int
	cur   string
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 04 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	total := 0
	for _, line := range in {
		total += minSolve(line)
	}
	return total
}

func part2(in input) output {
	whole := strings.Join(in, "")
	return minSolve(whole)
}

func canRepeat(s string, count int) bool {
	pattern := make([]rune, count)
	for i, char := range s {
		if char == '?' {
			continue
		}
		idx := i % count
		if pattern[idx] == 0 {
			pattern[idx] = char
		}
		if char != pattern[idx] {
			return false
		}
	}
	return true

}

func minSolve(s string) int {
	for i := 0; i < len(s); i++ {
		if canRepeat(s, i+1) {
			return i + 1
		}
	}
	return math.MaxInt32
}
