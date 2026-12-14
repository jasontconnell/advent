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

type xy struct {
	x, y int
}

type light struct {
	id int
	pt xy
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
	g := connect(configs)
	return determineCenter(g)
}

func part2(in input) string {
	configs := parse(in)
	g := connect(configs)

	lights := []light{
		{id: 1, pt: xy{47, 39}},
		{id: 2, pt: xy{29, 59}},
		{id: 3, pt: xy{56, 35}},
	}

	pt := plotGrid(g, lights)

	return fmt.Sprintf("%d,%d", pt.x, pt.y)
}

func plotGrid(g common.Graph[int, int], lights []light) xy {
	m := make(map[int]xy)
	for _, l := range lights {
		m[l.id] = l.pt
	}

	for _, l := range lights {
		for _, l2 := range lights {
			if l.id == l2.id {
				continue
			}

			// path := g.DFS(l.id, l2.id)
			// log.Println(l, l2, path)

			// see what direction each step moves and add to the m based on l coords
		}
	}

	// the map the rest of the grid
	return m[2026]
}

func determineCenter(g common.Graph[int, int]) int {
	m := make(map[int][]int)
	for _, v := range g.GetVertices() {
		neighbors := g.Neighbors(v)
		if len(neighbors) == 2 {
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
