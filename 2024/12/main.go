package main

import (
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/jasontconnell/advent/common"
)

type input = []string
type output = int

type xy struct {
	x, y int
}

func (pt xy) add(p2 xy) xy {
	return xy{pt.x + p2.x, pt.y + p2.y}
}

func (pt xy) flip() xy {
	return xy{-pt.x, -pt.y}
}

type plot struct {
	c rune
}

func (p plot) String() string {
	return "'" + string(p.c) + "'"
}

// keep track of single edge like 9,3 on right side 1,0
type edge struct {
	pt, side xy
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2024 day 12 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	m := parse(in)
	regions := findRegions(m)
	return getFenceCost(regions, false)
}

func part2(in input) output {
	m := parse(in)
	regions := findRegions(m)
	return getFenceCost(regions, true)
}

func getLetter(region map[xy]plot) rune {
	for _, v := range region {
		return v.c
	}
	return '.'
}

func getFenceCost(regions []map[xy]plot, discount bool) int {
	total := 0
	for _, r := range regions {
		var fences int
		if discount {
			letter := string(getLetter(r))
			debug := letter == "C"
			fences = getRegionSides(r, debug)
			if debug {
				log.Println("           ", letter, "calced fences", len(r), "*", fences, "=", fences*len(r))
			}
		} else {
			fences = getRegionPerimeterLen(r)
		}
		total += len(r) * fences
	}
	return total
}

func getRegionSides(m map[xy]plot, debug bool) int {
	e := getOuterPoints(m)
	em := make(map[xy]int)
	for _, e := range e {
		em[e]++
	}
	if debug {
		log.Println("points", e)
		log.Println("em", em)
	}
	deltas := []xy{{1, 0}, {0, 1}}
	visit := make(map[edge]bool)

	sides := 0
	for _, k := range e {
		if debug {
			log.Println(k, "is", em[k])
		}
		n := em[k]
		if n <= 0 {
			continue
		}

		sub := false
		for _, d := range deltas {
			ev := edge{k, d}
			if _, ok := visit[ev]; ok {
				continue
			}
			visit[ev] = true
			epa := getConnectedLine(em, k, d)
			if debug {
				log.Println(" - --- line")
				fmt.Println(epa)
				for _, ep := range epa {
					log.Print(ep, em[ep])
				}
			}
			if len(epa) == 1 {
				if em[epa[0]] > 0 {
					em[epa[0]]--
					sub = true
				}
			} else if len(epa) > 1 {
				for _, p := range epa {
					if em[p] > 0 {
						em[p]--
						sub = true
					}
				}
			}
		}
		if sub {
			sides++
		}
		if debug {
			log.Println("sides    ", sides, sub)
		}

	}

	return sides
}

func getConnectedLine(m map[xy]int, start xy, d xy) []xy {
	queue := []xy{start}
	points := []xy{}
	visit := make(map[xy]bool)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if _, ok := visit[cur]; ok {
			continue
		}

		if _, ok := m[cur]; !ok {
			continue
		}

		visit[cur] = true

		points = append(points, cur)

		queue = append(queue, cur.add(d))
		queue = append(queue, cur.add(d.flip()))
	}

	sortPoints(points)
	return points
}

func sortPoints(list []xy) {
	sort.Slice(list, func(i, j int) bool {
		less := list[i].x < list[j].x
		if list[i].x == list[j].x {
			less = list[i].y < list[j].y
		}
		return less
	})
}

func getOuterPoints(m map[xy]plot) []xy {
	deltas := []xy{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	edges := []xy{}
	for k := range m {
		for _, s := range deltas {
			cp := k.add(s)
			if _, ok := m[cp]; !ok {
				edges = append(edges, cp)
			}
		}
	}

	sortPoints(edges)

	return edges
}

func getRegionPerimeterLen(m map[xy]plot) int {
	perimeter := 0
	for cur := range m {
		sides := []xy{{cur.x + 1, cur.y}, {cur.x - 1, cur.y}, {cur.x, cur.y + 1}, {cur.x, cur.y - 1}}
		total := 4
		for _, s := range sides {
			if _, ok := m[s]; ok {
				total--
			}
		}
		perimeter += total
	}
	return perimeter
}

func findRegions(m map[xy]plot) []map[xy]plot {
	regions := []map[xy]plot{}

	tested := make(map[xy]bool)

	for cur := range m {
		if _, ok := tested[cur]; ok {
			continue
		}

		region := getRegionAt(m, cur)
		for k := range region {
			tested[k] = true
		}
		regions = append(regions, region)
	}

	return regions
}

func getRegionAt(m map[xy]plot, pt xy) map[xy]plot {
	region := make(map[xy]plot)
	visited := make(map[xy]bool)

	c := m[pt].c

	queue := []xy{pt}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if _, ok := visited[cur]; ok {
			continue
		}

		if b, ok := m[cur]; !ok || b.c != c {
			continue
		}

		visited[cur] = true
		region[cur] = m[cur]

		mvs := []xy{{cur.x + 1, cur.y}, {cur.x - 1, cur.y}, {cur.x, cur.y + 1}, {cur.x, cur.y - 1}}
		queue = append(queue, mvs...)
	}

	return region
}

func parse(in []string) map[xy]plot {
	m := make(map[xy]plot)
	for y := 0; y < len(in); y++ {
		for x := 0; x < len(in[y]); x++ {
			pt := xy{x, y}
			m[pt] = plot{c: rune(in[y][x])}
		}
	}
	return m
}
