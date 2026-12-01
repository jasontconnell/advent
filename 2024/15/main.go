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

type xy struct {
	x, y int
}

func (p xy) add(p2 xy) xy {
	return xy{p.x + p2.x, p.y + p2.y}
}

func (p xy) flip() xy {
	return xy{p.x * -1, p.y * -1}
}

type block struct {
	wall, box, open   bool
	boxleft, boxright bool
}

type grid map[xy]block

func print(g grid, r xy, w, h int) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			pt := xy{x, y}
			b, ok := g[pt]
			if !ok {
				continue
			}
			if r == pt {
				fmt.Print("@")
			} else if b.wall {
				fmt.Print("#")
			} else if b.box {
				if !b.boxleft && !b.boxright {
					fmt.Print("O")
				} else if b.boxleft {
					fmt.Print("[")
				} else if b.boxright {
					fmt.Print("]")
				}
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}

type dir int

const (
	Up dir = iota
	Down
	Left
	Right
)

func (d dir) xy() xy {
	var p xy
	switch d {
	case Up:
		p.y = -1
	case Down:
		p.y = 1
	case Left:
		p.x = -1
	case Right:
		p.x = 1
	}
	return p
}

var sdirs string = "^V<>"

func getDir(r rune) dir {
	var d dir
	switch r {
	case '^':
		d = Up
	case 'v':
		d = Down
	case '<':
		d = Left
	case '>':
		d = Right
	}
	return d
}

func (d dir) String() string {
	return string(sdirs[int(d)])
}

func main() {
	in, err := common.ReadStrings(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2024 day 15 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	m, start, dirs := parse(in)
	m, _ = navigate(m, start, dirs, false)
	return calcGPS(m)
}

func part2(in input) output {
	for i := 0; i < len(in); i++ {
		in[i] = double(in[i])
	}
	m, start, dirs := parse(in)
	log.Println(start, len(dirs))
	// print(m, start)
	c := connectedBoxes(m, xy{7, 4}, Up, true, true)
	log.Println(c)
	print(c, xy{7, 5}, 20, 10)
	return 0
}

func navigate(m grid, robot xy, dirs []dir, bigbox bool) (grid, xy) {
	cur := robot

	for _, d := range dirs {
		np := cur.add(d.xy())
		b, ok := m[np]
		if !ok {
			continue
		}
		if b.open {
			cur = np
		}
		if b.wall || b.open {
			continue
		}
		if b.box {
			if canMove(m, np, d, bigbox) {
				m = moveRobot(m, cur, d, bigbox)

			}
		}
	}
	return m, cur
}

func calcGPS(m grid) int {
	total := 0
	for pt, b := range m {
		if b.box && !b.boxright {
			total += pt.x + pt.y*100
		}
	}
	return total
}

func moveRobot(m grid, start xy, d dir, bigbox bool) grid {
	return m
}

func connectedBoxes(m grid, start xy, d dir, bigbox, leftbox bool) map[xy]block {
	sb, ok := m[start]
	if !ok {
		return nil
	}
	if !sb.box {
		return nil
	}
	boxes := make(map[xy]block)
	if d == Left || d == Right {
		cur := start
		for {
			b, ok := m[cur]
			if !ok {
				break
			}
			if b.wall || b.open {
				break
			}
			if b.box {
				boxes[cur] = b
				cur = cur.add(d.xy())
			}
		}
	} else if d == Up || d == Down {
		if bigbox {
			if sb.boxleft {
				boxes[start] = sb
				next := start.add(Right.xy())
				boxes[next] = m[next]

				nextrow := start.add(d.xy())
				sm := connectedBoxes(m, nextrow, d, bigbox, true)
				for k, v := range sm {
					boxes[k] = v
				}
			} else if sb.boxright {
				boxes[start] = sb
				next := start.add(Left.xy())
				boxes[next] = m[next]

				nextrow := start.add(d.xy())
				sm := connectedBoxes(m, nextrow, d, bigbox, false)
				for k, v := range sm {
					boxes[k] = v
				}
			}
		} else {
			boxes[start] = sb
			next := start.add(d.xy())
			sm := connectedBoxes(m, next, d, bigbox, false)
			for k, v := range sm {
				boxes[k] = v
			}
		}
	}
	return boxes
}

func moveAll(m grid, start, end xy, d dir) grid {
	cur := end
	for cur != start {
		np := cur.add(d.xy().flip())
		f, t := m[cur], m[np]
		m[cur] = t
		m[np] = f
		cur = np
	}
	return m
}

func canMove(m grid, pt xy, d dir, bigbox bool) bool {
	b := m[pt]
	if b.wall {
		return false
	}
	if b.open {
		return true
	}
	if d == Left || d == Right {
		next := pt.add(d.xy())
		if b.box {
			return canMove(m, next, d, bigbox)
		}
	} else {
		if b.boxleft {
			nr := pt.add(d.xy())
			leftopen := canMove(m, nr, d, bigbox)
			rightopen := canMove(m, nr.add(Right.xy()), d, bigbox)
			return leftopen && rightopen
		} else if b.boxright {
			leftopen := canMove(m, pt.add(d.xy()).add(Left.xy()), d, bigbox)
			rightopen := canMove(m, pt.add(d.xy()), d, bigbox)
			return leftopen && rightopen
		}
	}
	return false
}

func double(in string) string {
	s := strings.ReplaceAll(in, "#", "##")
	s = strings.ReplaceAll(s, "O", "[]")
	s = strings.ReplaceAll(s, ".", "..")
	s = strings.ReplaceAll(s, "@", "@.")
	return s
}

func parse(in []string) (grid, xy, []dir) {
	m := make(grid)
	dirs := []dir{}
	var robot xy
	for y, line := range in {
		for x, c := range line {
			pt := xy{x, y}
			var b block
			isb := true
			switch c {
			case '#':
				b.wall = true
			case '[':
				b.box = true
				b.boxleft = true
			case ']':
				b.box = true
				b.boxright = true
			case 'O':
				b.box = true
			case '.':
				b.open = true
			case '@':
				robot = pt
				b.open = true
			case '^', 'v', '<', '>':
				d := getDir(c)
				dirs = append(dirs, d)
				isb = false
			default:
				continue
			}
			if isb {
				m[pt] = b
			}
		}
	}

	return m, robot, dirs
}
