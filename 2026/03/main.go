package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jasontconnell/advent/common"
)

type input = []string
type output = int

type xy struct {
	x, y int
}

func minmax(m map[xy]bool) (xy, xy) {
	min, max := xy{}, xy{}
	for k := range m {
		if k.x < min.x {
			min.x = k.x
		}
		if k.y < min.y {
			min.y = k.y
		}
		if k.x > max.x {
			max.x = k.x
		}
		if k.y > max.y {
			max.y = k.y
		}
	}
	return min, max
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 03 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	m := parse(in)
	return countSquares(m)
}

func part2(in input) output {
	return 0
}

func countSquares(m map[xy]bool) int {
	count := 0
	_, max := minmax(m)
	for k := range m {
		if !m[k] {
			continue
		}
		trees := getTreesInX(m, k, max)

		for _, t := range trees {
			xd := t.x - k.x
			corners := []xy{
				{k.x, k.y + xd},
				{k.x + xd, k.y + xd},
			}

			issquare := true
			for _, c := range corners {
				if _, ok := m[c]; !ok {
					issquare = false
				}
			}
			if issquare {
				count++
			}
		}
	}
	return count
}

func getTreesInX(m map[xy]bool, pt, max xy) []xy {
	trees := []xy{}
	for x := pt.x + 1; x <= max.x; x++ {
		tt := xy{x, pt.y}
		if tree, ok := m[tt]; ok && tree {
			trees = append(trees, tt)
		}
	}
	return trees
}

func parse(in input) map[xy]bool {
	m := make(map[xy]bool)
	for y, line := range in {
		for x, c := range line {
			pt := xy{x, y}
			if c == '#' {
				m[pt] = true
			}
		}
	}
	return m
}
