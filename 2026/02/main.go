package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jasontconnell/advent/common"
)

type input = string
type output = int

const WAYPOINTS string = "roygbv"

func main() {
	in, err := common.ReadString(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 02 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	return traverse(WAYPOINTS, in)
}

func part2(in input) output {
	s := rearrange(WAYPOINTS, in)
	log.Println(s)
	return traverse(WAYPOINTS, s)
}

func traverse(waypoints, program string) int {
	idx := 0
	widx := 0

	done := false
	for !done {
		for range waypoints {
			if idx >= len(program) {
				done = true
				break
			}

			widx++
			ridx := widx % len(waypoints)
			c := waypoints[ridx]

			if c == program[idx] {
				idx++
			}

		}
	}
	return widx
}

func rearrange(waypoints, program string) string {
	tmp := []byte(program)

	// swap first r. the maximum is only when r is first for some reason?
	for i := 0; i < len(tmp); i++ {
		if tmp[i] == waypoints[0] && i > 0 {
			tmp[0], tmp[i] = tmp[i], tmp[0]
			break
		}
	}

	for i := 0; i < len(tmp)-1; i++ {
		nfi := nextFurthestIndex(waypoints, string(tmp[i:]))

		if nfi == -1 {
			continue
		}
		tmp[i+1], tmp[i+nfi] = tmp[i+nfi], tmp[i+1]
	}

	return string(tmp)
}

func nextFurthestIndex(waypoints, program string) int {
	max := -1
	maxidx := -1
	cur := program[0]

	for i := 1; i < len(program); i++ {
		dist := distance(cur, program[i], waypoints)
		if dist > max {
			max = dist
			maxidx = i
		}
		if dist == len(waypoints) {
			break
		}
	}
	return maxidx
}

func distance(a, b byte, waypoints string) int {
	aidx, bidx := -1, -1
	for i := range waypoints {
		if waypoints[i] == a {
			aidx = i
		}
		if waypoints[i] == b {
			bidx = i
		}
	}

	dist := 0
	if aidx < bidx {
		dist = bidx - aidx
	} else if aidx == bidx {
		dist = len(waypoints)
	} else {
		dist = len(waypoints) - aidx + bidx
	}
	return dist
}
