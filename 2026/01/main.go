package main

import (
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/jasontconnell/advent/common"
)

type input = []int
type output = int

func main() {
	in, err := common.ReadInts(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 01 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	sorted := sortOccurence(in)
	return sorted[0] * sorted[1] * sorted[2]
}

func part2(in input) output {
	sorted := sortOccurence(in)
	end := len(sorted) - 1
	return sorted[end] * sorted[end-1] * sorted[end-2]
}

func sortOccurence(list []int) []int {
	m := make(map[int]int)
	for _, x := range list {
		m[x]++
	}

	var clist []int
	for k := range m {
		clist = append(clist, k)
	}
	slices.SortFunc(clist, func(i, j int) int {
		c1, c2 := m[i], m[j]
		return c2 - c1
	})
	return clist
}
