// Conway's Life with fixed or toroidal edges and exact cycle skipping.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type grid [][]bool
type report struct {
	Grid               []string
	Population         int
	Generations        int
	DetectedPeriod     int
	EvaluatedSteps     int
	SkippedGenerations int
}

func parse(text string) (grid, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	if len(lines) < 3 || len(lines) > 80 || len(lines[0]) < 3 || len(lines[0]) > 80 {
		return nil, fmt.Errorf("dimensions must be 3..80")
	}
	g := make(grid, len(lines))
	for y, line := range lines {
		if len(line) != len(lines[0]) {
			return nil, fmt.Errorf("ragged grid")
		}
		g[y] = make([]bool, len(line))
		for x, c := range []byte(line) {
			if c != '#' && c != '.' {
				return nil, fmt.Errorf("only # and . are allowed")
			}
			g[y][x] = c == '#'
		}
	}
	return g, nil
}
func rows(g grid) []string {
	out := make([]string, len(g))
	for y := range g {
		var b strings.Builder
		for _, alive := range g[y] {
			if alive {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		out[y] = b.String()
	}
	return out
}
func next(g grid, wrap bool) grid {
	h, w := len(g), len(g[0])
	out := make(grid, h)
	for y := 0; y < h; y++ {
		out[y] = make([]bool, w)
		for x := 0; x < w; x++ {
			count := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					ny, nx := y+dy, x+dx
					if wrap {
						ny = (ny + h) % h
						nx = (nx + w) % w
					}
					if ny >= 0 && ny < h && nx >= 0 && nx < w && g[ny][nx] {
						count++
					}
				}
			}
			out[y][x] = count == 3 || (g[y][x] && count == 2)
		}
	}
	return out
}
func simulate(g grid, steps int, wrap bool) (report, error) {
	var out report
	if steps < 0 || steps > 1000000 {
		return out, fmt.Errorf("steps must be 0..1000000")
	}
	// Re-parse to validate dimensions and make an independent copy.
	copyGrid, e := parse(strings.Join(rows(g), "\n"))
	if e != nil {
		return out, e
	}
	g = copyGrid
	seen := map[string]int{}
	generation := 0
	for generation < steps {
		key := strings.Join(rows(g), "\n")
		if previous, ok := seen[key]; ok {
			period := generation - previous
			if out.DetectedPeriod == 0 {
				out.DetectedPeriod = period
			}
			skip := (steps - generation) / period
			if skip > 0 {
				delta := skip * period
				generation += delta
				out.SkippedGenerations += delta
				if generation == steps {
					break
				}
			}
		} else {
			seen[key] = generation
		}
		if out.EvaluatedSteps >= 5000 {
			return out, fmt.Errorf("no completion within 5000 evaluated steps")
		}
		g = next(g, wrap)
		generation++
		out.EvaluatedSteps++
	}
	out.Grid = rows(g)
	out.Generations = steps
	for _, row := range g {
		for _, v := range row {
			if v {
				out.Population++
			}
		}
	}
	return out, nil
}
func run() error {
	path := flag.String("input", "", "ASCII grid file")
	steps := flag.Int("steps", 100, "generations, 0..1000000")
	wrap := flag.Bool("wrap", false, "toroidal edges")
	flag.Parse()
	if *path == "" || flag.NArg() != 0 {
		return fmt.Errorf("provide -input FILE")
	}
	file, e := os.Open(*path)
	if e != nil {
		return e
	}
	defer file.Close()
	data, e := io.ReadAll(io.LimitReader(file, 16385))
	if e != nil {
		return e
	}
	if len(data) > 16384 {
		return fmt.Errorf("file exceeds 16 KiB")
	}
	g, e := parse(string(data))
	if e != nil {
		return e
	}
	out, e := simulate(g, *steps, *wrap)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
