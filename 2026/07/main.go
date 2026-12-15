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

type xy struct {
	x, y int
}

type node struct {
	name         string
	pt           xy
	fromName     string
	betweenNames []string

	betweenNodes []*node
	fromNode     *node
	known        bool
}

func (n *node) String() string {
	s := ""
	s = n.name
	if n.fromNode != nil {
		s += " from " + n.fromNode.name + fmt.Sprintf("%v", n.pt)
	} else if len(n.betweenNodes) > 0 {
		s += " between " + n.betweenNodes[0].name + " and " + n.betweenNodes[1].name
	}

	return s
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 07 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) string {
	m := parseInput(in)
	pt := findNodeCoords(m["SHOVEL"], m)
	return fmt.Sprintf("%d,%d", pt.x, pt.y)
}

func part2(in input) output {
	return 0
}

func findNodeCoords(n *node, m map[string]*node) xy {
	if n.known {
		return n.pt
	}

	if n.fromNode != nil {
		if !n.fromNode.known {
			fpt := findNodeCoords(n.fromNode, m)
			n.fromNode.known = true
			n.fromNode.pt = fpt
		}
		return xy{n.fromNode.pt.x + n.pt.x, n.fromNode.pt.y + n.pt.y}
	}

	if len(n.betweenNodes) == 2 {
		n1, n2 := n.betweenNodes[0], n.betweenNodes[1]
		if !n1.known {
			n1pt := findNodeCoords(n1, m)
			n1.known = true
			n1.pt = n1pt
		}

		if !n2.known {
			n2pt := findNodeCoords(n2, m)
			n2.known = true
			n2.pt = n2pt
		}

		return xy{(n1.pt.x + n2.pt.x) / 2, (n1.pt.y + n2.pt.y) / 2}
	}

	return xy{-10000, -10000}
}

func parseInput(in input) map[string]*node {
	m := make(map[string]*node)
	for _, line := range in {
		p := strings.FieldsFunc(line, func(x rune) bool {
			return x == ' ' || x == ','
		})

		var coords xy
		var betweens []string
		var fromName string

		name := p[0]
		ab := p[2]
		known := false
		if ab == "at" {
			x, _ := strconv.Atoi(p[3])
			y, _ := strconv.Atoi(p[4])
			coords = xy{x, y}
			known = true
		} else if ab == "between" {
			betweens = []string{p[3], p[5]}
		} else {
			fromName = p[5]
			x, _ := strconv.Atoi(p[2])
			y, _ := strconv.Atoi(p[3])
			coords = xy{x, y}
		}

		n := &node{
			name:         name,
			betweenNames: betweens,
			pt:           coords,
			fromName:     fromName,
			known:        known,
		}

		m[name] = n
	}

	for _, v := range m {
		if v.fromName != "" {
			n, ok := m[v.fromName]
			if ok {
				v.fromNode = n
			}
		} else if len(v.betweenNames) > 0 {
			for _, bnm := range v.betweenNames {
				n, ok := m[bnm]
				if ok {
					v.betweenNodes = append(v.betweenNodes, n)
				}
			}
		}
	}

	return m
}
