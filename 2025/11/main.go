package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jasontconnell/advent/common"
)

type input = []string
type output = int

type node struct {
	name    string
	outputs []*node
	onames  []string
}

type state struct {
	cur  string
	path []string
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2025 day 11 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	m := parseInput(in)
	return traverse(m, "you", nil)
}

func part2(in input) output {
	m := parseInput(in)
	return traverse(m, "svr", []string{"dac", "fft"})
}

func traverse(m map[string]*node, start string, include []string) int {
	queue := common.NewQueue[state, int]()

	queue.Enqueue(state{cur: start, path: []string{start}})
	total := 0

	for queue.Any() {
		cur := queue.Dequeue()

		log.Println(len(cur.path))

		if cur.cur == "out" {
			if include != nil {
				log.Println(cur.path)
				found := false
				for _, p := range cur.path {
					for _, i := range include {
						if p == i {
							found = true
							break
						}
					}
				}
				if found {
					log.Println("found include", cur.path)
					total++
				}
			} else {
				total++
			}
			continue
		}

		n := m[cur.cur]
		for _, o := range n.outputs {
			if o == nil {
				log.Println("o is nil", cur.cur, cur.path)
			}
			cp := make([]string, len(cur.path))
			copy(cp, cur.path)
			cp = append(cp, o.name)

			ns := state{cur: o.name, path: cp}
			queue.Enqueue(ns)
		}
	}
	return total
}

func parseInput(in input) map[string]*node {
	m := make(map[string]*node)
	for _, line := range in {
		sp := strings.Fields(line)

		n := &node{outputs: []*node{}, onames: []string{}}
		for i, tk := range sp {
			if i == 0 {
				n.name = tk[:len(tk)-1]
			} else {
				n.onames = append(n.onames, tk)
			}
		}
		m[n.name] = n
	}

	for _, n := range m {
		for _, o := range n.onames {
			if _, ok := m[o]; !ok {
				m[o] = &node{name: o, outputs: []*node{}}
			}
			n.outputs = append(n.outputs, m[o])
		}
	}

	return m
}
