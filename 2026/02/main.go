package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jasontconnell/advent/common"
)

type input = string
type output = int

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
	return traverse("roygbv", in)
}

func part2(in input) output {
	return 0
}

func traverse(waypoints string, program string) int {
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
				log.Println(widx, idx, c, program[idx], string(c), string(program[idx]))
				idx++
			}

		}
	}
	return widx
}
