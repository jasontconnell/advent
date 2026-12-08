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

type config struct {
	id          int
	connections []int
}

type light struct {
	id          int
	connections []*light
	ids         []int
}

type state struct {
	id   int
	dist int
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 06 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	configs := parse(in)
	m := connect(configs)
	return determineCenter(m)
}

func part2(in input) output {
	return 0
}

func determineCenter(g common.Graph[int, int]) int {
	m := make(map[int][]int)
	for _, v := range g.GetVertices() {
		edges := g.GetEdgesFrom(v)
		if len(edges) == 2 {
			for _, c := range g.GetVertices() {
				if c == v {
					continue
				}

				path := g.BFS(v, c)

				if _, ok := m[c]; !ok {
					m[c] = []int{}
				}

				m[c] = append(m[c], len(path))
			}
		}
	}

	center := -1
	for k, v := range m {
		iscenter := true
		for j := 1; j < len(v); j++ {
			if v[j] != v[j-1] {
				iscenter = false
				break
			}
		}
		if iscenter {
			center = k
		}
	}
	return center
}

func connect(configs []config) common.Graph[int, int] {
	g := common.NewGraph[int]()

	for _, c := range configs {
		g.AddVertex(c.id)
		for _, cc := range c.connections {
			g.AddVertex(cc)
			g.AddEdge(c.id, cc)
		}
	}
	return g
}

func parse(in []string) []config {
	configs := []config{}
	for _, line := range in {
		sp := strings.Split(line, "-")
		id, _ := strconv.Atoi(sp[0])

		c := config{id: id, connections: []int{}}

		cs := strings.Split(sp[1], ",")
		for _, csid := range cs {
			cid, _ := strconv.Atoi(csid)
			c.connections = append(c.connections, cid)
		}
		configs = append(configs, c)
	}
	return configs
}
