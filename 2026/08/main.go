package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/jasontconnell/advent/common"
)

type input = []string
type output = int

type requirements struct {
	seed          string
	start, length int
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 08 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) string {
	req := parseInput(in)
	rev := applyAlgorithm(req.seed, req.start, req.length)
	return rev[req.start-1 : req.start+req.length-1]
}

func part2(in input) output {
	return 0
}

func applyAlgorithm(s string, l, pwdl int) string {
	reached := false
	i := 0

	res := s
	for !reached {
		ss := res[i : i+i+1]
		reverse := reverseString(ss)
		res += reverse
		i++
		reached = len(res) >= l+pwdl

	}

	return res
}

func reverseString(s string) string {
	cp := make([]rune, len(s))
	end := len(s) - 1

	for i := 0; i < len(s); i++ {
		cp[i] = rune(s[i])
	}

	for i := 0; i <= end/2; i++ {
		cp[i], cp[end-i] = cp[end-i], cp[i]
	}

	return string(cp)
}

func parseInput(lines input) requirements {
	req := requirements{}
	for i := range lines {
		sp := strings.Split(lines[i], ":")
		x, _ := strconv.Atoi(strings.Trim(sp[1], " "))
		switch i {
		case 0:
			req.seed = strings.Trim(sp[1], " ")
		case 1:
			req.start = x
		case 2:
			req.length = x
		}
	}
	return req
}
