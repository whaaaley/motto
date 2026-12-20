//go:build unix

// Command bench times motto against commitlint and writes results.json and results.svg.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type spread struct {
	Min    float64 `json:"min"`
	Median float64 `json:"median"`
	Max    float64 `json:"max"`
}

type row struct {
	Tool    string `json:"tool"`
	Version string `json:"version"`
	Time    spread `json:"time"`
	Memory  spread `json:"memory"`
	times   []float64
	peaks   []float64
	command []string
}

func main() {
	if len(os.Args) != 7 {
		fail("usage: bench <runs> <message file> <motto> <version> <commitlint's cli.js> <version>")
	}
	runs, err := strconv.Atoi(os.Args[1])
	if err != nil || runs < 1 {
		fail("bench: the runs must be a positive number")
	}
	message, err := os.ReadFile(os.Args[2])
	if err != nil {
		fail("bench: " + err.Error())
	}
	rows := []*row{
		{Tool: "motto", Version: os.Args[4], command: []string{os.Args[3], "--file", os.Args[2]}},
		{Tool: "commitlint", Version: os.Args[6], command: []string{"node", os.Args[5]}},
	}
	// The tools take turns, so a busy moment slows both, and the first three rounds only warm the caches.
	for i := range runs + 3 {
		for _, r := range rows {
			command := exec.Command(r.command[0], r.command[1:]...)
			// commitlint looks for its config in the folder it runs in, which holds no motto.toml, so both run on defaults.
			command.Dir, command.Stdin = filepath.Dir(os.Args[2]), bytes.NewReader(message)
			start := time.Now()
			out, err := command.CombinedOutput()
			took := time.Since(start)
			if err != nil {
				fail(fmt.Sprintf("bench: %s: %v: %s", r.Tool, err, out))
			}
			if i >= 3 {
				r.times = append(r.times, float64(took.Microseconds())/1000)
				r.peaks = append(r.peaks, peak(command.ProcessState))
			}
		}
	}
	for _, r := range rows {
		r.Time, r.Memory = summary(r.times), summary(r.peaks)
	}
	text, err := json.MarshalIndent(map[string]any{"go": runtime.Version(), "platform": runtime.GOOS, "arch": runtime.GOARCH, "runs": runs, "rows": rows}, "", "  ")
	if err == nil {
		err = os.WriteFile("results.json", append(text, '\n'), 0o644)
	}
	if err == nil {
		err = os.WriteFile("results.svg", []byte(chart(rows)), 0o644)
	}
	if err != nil {
		fail("bench: " + err.Error())
	}
}

// peak gives the most memory the process held in MiB, which macOS counts in bytes and the others in KiB.
func peak(state *os.ProcessState) float64 {
	most := float64(state.SysUsage().(*syscall.Rusage).Maxrss) / 1024
	if runtime.GOOS == "darwin" {
		most /= 1024
	}
	return most
}

func summary(values []float64) spread {
	slices.Sort(values)
	return spread{values[0], values[len(values)/2], values[len(values)-1]}
}

func chart(rows []*row) string {
	var out strings.Builder
	y := 0
	text := func(x int, class, anchor, value string) {
		fmt.Fprintf(&out, `<text x="%d" y="%d" class="%s" text-anchor="%s">%s</text>`+"\n", x, y+11, class, anchor, value)
	}
	section := func(title, unit string, pick func(*row) spread) {
		text(0, "heading", "start", title)
		y += 22
		most := max(pick(rows[0]).Median, pick(rows[1]).Median)
		for _, r := range rows {
			value := pick(r).Median
			text(0, "label", "start", r.Tool+" "+r.Version)
			fmt.Fprintf(&out, `<rect x="190" y="%d" width="%.1f" height="14" rx="2" fill="#2f81f7"/>`+"\n", y, max(1, value/most*430))
			text(720, "label", "end", fmt.Sprintf("%.1f %s", value, unit))
			y += 22
		}
		y += 12
	}
	section("Time per message, median", "ms", func(r *row) spread { return r.Time })
	section("Peak memory, median", "MiB", func(r *row) spread { return r.Memory })
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 720 %d" role="img" aria-label="Time and peak memory of motto and commitlint">
<style>text{font:12px ui-sans-serif,system-ui,sans-serif}.label{fill:#6e7781}.heading{fill:#8c959f;font-weight:600}</style>
%s</svg>
`, y-12, out.String())
}

func fail(reason string) {
	fmt.Fprintln(os.Stderr, reason)
	os.Exit(2)
}
