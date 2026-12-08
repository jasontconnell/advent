package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/jasontconnell/advent/common"
)

type input = string
type output = int

type Button struct {
	op   func(i int) int
	text string
}

func (b Button) String() string {
	return b.text
}

type state struct {
	total int
}

func main() {
	in, err := common.ReadString(common.InputFilename(os.Args))
	if err != nil {
		log.Fatal(err)
	}

	p1, p1time := common.Time(part1, in)
	p2, p2time := common.Time(part2, in)

	w := common.TeeOutput(os.Stdout)
	fmt.Fprintln(w, "--2026 day 05 solution--")
	fmt.Fprintln(w, "Part 1:", p1)
	fmt.Fprintln(w, "Part 2:", p2)
	fmt.Printf("Time %v (%v, %v)", p1time+p2time, p1time, p2time)
}

func part1(in input) output {
	b := parse(in)
	combos := common.AllCombinations(b, 3)
	sum := 0
	m := make(map[int]string)
	for _, list := range combos {
		x := pressAll(list)
		if _, ok := m[x]; !ok {
			m[x] = fmt.Sprint(list)
			sum += x
		}
	}
	return sum
}

func part2(in input) output {
	return pressAny(parse(in))
}

func pressAll(buttons []Button) int {
	total := 0
	for _, b := range buttons {
		total = b.op(total)
	}
	return total
}

func pressAny(buttons []Button) int {
	v := make(map[int]int)

	queue := common.NewQueue[state, int]()
	queue.Enqueue(state{total: 0})

	for queue.Any() {
		cur := queue.Dequeue()

		if _, ok := v[cur.total]; ok {
			continue
		}
		v[cur.total] = cur.total

		for _, b := range buttons {
			c := b.op(cur.total)
			if c == cur.total {
				continue
			}
			queue.Enqueue(state{total: c})
		}
	}

	total := 0
	for k := range v {
		total += k
	}
	return total
}

func parse(s string) []Button {
	buttons := []Button{}
	sp := strings.Split(s, " ")
	for _, s1 := range sp {
		s1 = strings.Trim(s1, "[]")
		b := parseButton(s1)

		buttons = append(buttons, b)
	}
	return buttons
}

func guard(f func(i int) int) func(i int) int {
	return func(i int) int {
		x := f(i)
		if x > 9999 {
			x = i
		}
		return x
	}
}

func parseButton(s string) Button {
	var b Button
	switch s[0] {
	case 'b': // bksp
		b = Button{
			op: guard(func(i int) int {
				i = i / 10
				return i
			}),
			text: s,
		}
	case 'o': // oct
		b = Button{
			op: guard(func(i int) int {
				s3 := strconv.FormatInt(int64(i), 8)
				i, _ = strconv.Atoi(s3)
				return i
			}),
			text: s,
		}
	case '/': // div
		v, _ := strconv.Atoi(s[1:])
		b = Button{
			op: guard(func(i int) int {
				if i == 0 {
					return 0
				}
				i = i / v
				return i
			}),
			text: s,
		}
	case '*': // mult
		v, _ := strconv.Atoi(s[1:])
		b = Button{
			op: guard(func(i int) int {
				i = i * v
				return i
			}),
			text: s,
		}
	default:
		if !strings.Contains(s, "-") {
			v, _ := strconv.Atoi(s)
			b = Button{
				op: guard(func(i int) int {
					if i == 0 {
						return v
					}
					return (i * 10) + v
				}),
				text: s,
			}
		} else {
			p := strings.Split(s, "->")
			x, y := p[0], p[1]
			b = Button{
				op: guard(func(i int) int {
					s3 := strconv.Itoa(i)
					n3 := strings.ReplaceAll(s3, x, y)
					i, _ = strconv.Atoi(n3)
					return i
				}),
				text: s,
			}
		}
	}
	return b
}
