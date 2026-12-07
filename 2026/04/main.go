package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"sort"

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
		// getComplexity(line)
		total += minSolve(line)
	}
	return total
}

func part2(in input) output {
	return 0
}

func minSolve(s string) int {
	mvs := getMoves(s)

	min := math.MaxInt32
	for _, mv := range mvs {
		if len(mv) > min {
			continue
		}
		if solved(s, mv) {
			if len(mv) < min {
				min = len(mv)
			}
		}
	}

	if min == math.MaxInt32 {
		log.Println("couldn't solve", s, mvs)
	}
	return min
}

func anyQs(s string) bool {
	for _, c := range s {
		if c == '?' {
			return true
		}
	}
	return false
}

func solved(s string, moves string) bool {
	s2 := ""
	midx := 0
	for len(s2) < len(s) {
		s2 = s2 + string(moves[midx])
		midx = (midx + 1) % len(moves)
	}

	solved := true
	for i, c := range s {
		if c == '?' {
			continue
		}
		if c != rune(s2[i]) {
			solved = false
		}
	}

	return solved
}

func getMoves(s string) []string {
	u := getUnique(s)

	if len(u) == 0 {
		return []string{string(WAYPOINTS[0])} // any letter will solve
	}

	if len(u) == 1 {
		return []string{string(u[0])}
	}

	list := []string{}
	if !anyQs(s) {
		for i := 1; i < len(s); i++ {
			list = append(list, string(s[:i]))
		}
		list = append(list, s)
		return list
	}

	for sidx, c := range s {
		if c == '?' {
			if len(list) == 0 { // starts with ?
				for _, uc := range u {
					list = append(list, string(uc))
				}
				continue
			}

			var nlist []string
			for _, c2 := range u {
				for i := 0; i < len(list); i++ {
					s2 := list[i]
					if len(s2) == sidx {
						nlist = append(nlist, s2+string(c2))
					}
				}
			}

			list = append(list, nlist...)
		} else {
			if len(list) == 0 {
				list = append(list, string(c))
				continue
			}

			for i := range list {
				if len(list[i]) == sidx {
					s3 := list[i]
					list = append(list, s3+string(c))
				}
			}
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return len(list[i]) < len(list[j])
	})

	return list
}

func getUnique(s string) []rune {
	m := make(map[rune]rune)
	list := []rune{}
	for _, c := range s {
		if _, ok := m[c]; !ok && c != '?' {
			m[c] = c
			list = append(list, c)
		}
	}
	return list
}
