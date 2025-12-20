// shancat.go
//
// A single-file sliding-window Shannon entropy visualization.
//   - Simple ASCII binned bar-chart renderer (stdout-friendly)
//   - tcell truecolor grid renderer (truecolor terminals like Alacritty/Kitty)
//   - Binning of many samples into a fixed-width display (so big files behave)
//
// Usage examples:
//	 shancat -in file.bin -mode ascii -wsize 2048 -wstep 1024
//	 shancat -in file.bin -mode tcell -wsize 256 -wstep 64
//
// Dependencies:
//	github.com/gdamore/tcell/v3
//	golang.org/x/term
//
// Build:
//	go get github.com/gdamore/tcell/v3
//	go get golang.org/x/term
//	go run shannon_poc.go ...

package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"time"

	tc "github.com/gdamore/tcell/v3"
	"golang.org/x/term"
)

// ----------------------------- Utilities -----------------------------------

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// mapRange linearly maps x from [a,b] -> [c,d]
func mapRange(x, a, b, c, d float64) float64 {
	if b == a {
		return c
	}

	t := (x - a) / (b - a)
	return c + t*(d-c)
}

// hsvToRGB converts HSV (h:0..360, s:0..1, v:0..1) to uint8 RGB
// Simple standard conversion
func hsvToRGB(h float64, s float64, v float64) (int32, int32, int32) {
	h = math.Mod(h, 360.0)

	if h < 0 {
		h += 360.0
	}

	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := v - c

	var r1, g1, b1 float64
	switch {
	case h < 60:
		r1, g1, b1 = c, x, 0
	case h < 120:
		r1, g1, b1 = x, c, 0
	case h < 180:
		r1, g1, b1 = 0, c, x
	case h < 240:
		r1, g1, b1 = 0, x, c
	case h < 300:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}

	r := uint8(clampFloat((r1+m)*255.0, 0, 255))
	g := uint8(clampFloat((g1+m)*255.0, 0, 255))
	b := uint8(clampFloat((b1+m)*255.0, 0, 255))

	return int32(r), int32(g), int32(b)
}

// --------------------------- Core Shannon math -----------------------------

// calcFreqMap builds a frequency map for the provided bytes (window-local).
func calcFreqMap(buf []byte) map[byte]uint64 {
	freq := make(map[byte]uint64, 256)
	for _, b := range buf {
		freq[b]++
	}
	return freq
}

// shannonFromFreq calculates Shannon entropy directly from a frequency map.
// windowSize must be > 0. Returns bits per symbol (0..log2(K)), for bytes K<=256 so max 8.
func shannonFromFreq(freq map[byte]uint64, windowSize int) float64 {
	if windowSize <= 0 {
		return 0.0
	}
	var h float64
	total := float64(windowSize)
	for _, c := range freq {
		p := float64(c) / total
		if p > 0 {
			h -= p * math.Log2(p)
		}
	}
	return h
}

// convenience: calculate entropy from raw bytes (counts internally)
func shannonEntropy(buf []byte) float64 {
	if len(buf) == 0 {
		return 0.0
	}

	freq := calcFreqMap(buf)
	return shannonFromFreq(freq, len(buf))
}

// ------------------------- Sliding window pipeline ------------------------

// slidingEntropy computes entropy for each sliding window over data.
// It returns a slice of float64 in the order of windows from left to right.
// windows: [0:W], [S:S+W], [2S:2S+W], ... (last partial window is also processed if disallowPartial)
func slidingEntropy(data []byte, window, step int, disallowPartial bool) []float64 {

	if window <= 0 {
		return nil
	}

	if step <= 0 {
		step = window
	}

	N := len(data)

	if N == 0 {
		return nil
	}

	values := make([]float64, 0, (N/window)+4)

	for i := 0; i+window <= N; i += step {
		buf := data[i : i+window]
		h := shannonEntropy(buf)
		values = append(values, h)
	}

	// handle remaining tail if not disallowed and non-empty
	if !disallowPartial {
		lastStart := (N / step) * step

		// ensure we didn't already handle tail
		if lastStart+window < N && lastStart < N {
			// process tail windows progressively until end
			for i := lastStart; i < N; i += step {
				end := i + window

				if end > N {
					end = N
				}

				if end-i <= 0 {
					break
				}

				h := shannonEntropy(data[i:end])
				values = append(values, h)
			}

		} else if (N%step) != 0 && len(values) == 0 {
			// corner case: file smaller than window and we didn't push any windows yet
			h := shannonEntropy(data)
			values = append(values, h)
		}
	} else if len(values) == 0 {
		// file smaller than window and partial not allowed -> compute single value
		if N > 0 {
			h := shannonEntropy(data)
			values = append(values, h)
		}
	}

	return values
}

// --------------------------- Binning / Compression --------------------------

/*
binAverage reduces many samples into "columns" amount of bins
by averaging values in each bin.

Strategy:
  - For sample index i in [0..len(values)-1] -> col = i * columns / len(values)
  - Sum into bins[col], keep counts
  - Then average bins[col] /= col_counter[col]

This preserves ordering and aggregates contiguous ranges into single columns.
*/
func binAverage(values []float64, columns int) []float64 {
	if columns <= 0 || len(values) == 0 {
		return nil
	}

	bins := make([]float64, columns)
	count := make([]int, columns)
	valen := len(values) // In valen's name pick better variable names!																						(b5)

	for i, v := range values {
		column := (i * columns) / valen

		if column >= columns {
			column = columns - 1
		}

		bins[column] += v
		count[column]++
	}

	for i := 0; i < columns; i++ {
		if count[i] > 0 {
			bins[i] /= float64(count[i])
		} else {
			bins[i] = 0
		}
	}

	return bins
}

// ------------------------- ASCII Renderer (stdout) ------------------------

func renderBarsASCII(bins []float64, height int) {
	if height <= 0 {
		height = 16
	}

	columns := len(bins)

	// rows from top (max) to bottom (min 0)
	for row := height; row >= 1; row-- {
		threshold := float64(row) * 8.0 / float64(height) // entropy range 0..8
		for _, v := range bins {
			if v >= threshold {
				fmt.Print("#")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}

	// footer: simple axis with ticks
	for range columns {
		fmt.Print("-")
	}

	fmt.Println()
	fmt.Println(PadRight("0", 6) + PadCenter("Entropy (bits)", columns-12) + fmt.Sprintf("%6.2f", 8.0))
}

// Helper/small padding utilities since fmt doesn't have padding functions (:
func PadRight(s string, w int) string {
	if len(s) >= w {
		return s
	}

	for len(s) < w {
		s = s + " "
	}

	return s
}

func PadCenter(s string, w int) string {
	if len(s) >= w {
		return s
	}

	total := w - len(s)
	left := total / 2
	right := total - left
	out := ""

	for range left {
		out += " "
	}

	out += s

	for range right {
		out += " "
	}

	return out
}

// ------------------------- tcell Truecolor Grid ----------------------------

// renderBinsTCell paints an entire screen with columns mapped left->right.
// If the terminal is wider than bins, each bin will draw multiple columns (stretch).
// Height uses full screen height optionally reserving top rows for HUD.
func renderBinsTCell(screen tc.Screen, bins []float64, hudTopRows int) {
	if screen == nil {
		return
	}
	screen.Clear()

	width, height := screen.Size()
	if height <= hudTopRows+1 || width <= 0 {
		screen.Show()
		return
	}

	draw_height := height - hudTopRows
	columns := len(bins)
	if columns == 0 {
		screen.Show()
		return
	}

	// For stretch mapping: for each screen column X, map to a bin index
	for sx := 0; sx < width; sx++ {
		// bin index
		bi := (sx * columns) / width

		if bi >= columns {
			bi = columns - 1
		}

		entropy := bins[bi] // 0..8
		// map entropy to color: use hue cycle (0..360) or greyscale
		// Color hue is proportional to entropy low -> blue-ish,
		// mid -> green/yellow, high -> red/white, may change this.
		// Use HSV: h = map entropy 0..8 -> 240..0 (blue->red)
		hue := mapRange(entropy, 0.0, 8.0, 240.0, 0.0)
		sat := 1.0

		val := mapRange(entropy, 0.0, 8.0, 0.25, 1.0) // darker low, brighter high
		r, g, b := hsvToRGB(hue, sat, val)
		bg := tc.NewRGBColor(r, g, b)

		// Vertical fill: draw column of height drawH with threshold mapping
		for sy := range draw_height {
			// Determine whether this row should be "filled" given entropy height
			// convert sy -> threshold value
			// row 0 (top) corresponds to entropy=8; bottom to 0
			rowEntropy := mapRange(float64(draw_height-1-sy), 0, float64(draw_height-1), 0.0, 8.0)
			var ch rune = ' '
			style := tc.StyleDefault.Background(bg)

			// If rowEntropy <= entropy, paint cell; else paint darker background
			if rowEntropy <= entropy {
				screen.SetContent(sx, sy+hudTopRows, ch, nil, style)
			} else {
				// Compute darker background for empty area
				er := mapRange(rowEntropy, 0.0, 8.0, 0.15, 0.45)
				r2, g2, b2 := hsvToRGB(mapRange(rowEntropy, 0, 8, 240.0, 0.0), 0.3, er)
				bg2 := tc.NewRGBColor(r2, g2, b2)
				screen.SetContent(sx, sy+hudTopRows, ch, nil, tc.StyleDefault.Background(bg2))
			}
		}
	}

	screen.Show()
}

// Despite having tcell, we need to query the terminal side independent of it,
// because once we create a tcell Screen, it takes over the terminal and we
// might want to render ASSCII charts, which need terminal size info for but
// breaks with tcell active.

func getTerminalSize() (int, int, error) {
	fd := int(os.Stdout.Fd())
	w, h, err := term.GetSize(fd)
	if err != nil {
		return 80, 24, err
	}
	return w, h, nil
}

// ------------------------------- Entrypoint ---------------------------------

var (
	inPath          = flag.String("i", "-", "Input file path (stdin by default)")
	wsize           = flag.Int("sw", 256, "Window size in bytes")
	wstep           = flag.Int("st", 96, "Step size in bytes")
	ascii_mode      = flag.Bool("ac", false, "Render an ASCII chart instead of using tcell.")
	height          = flag.Int("acr", 24, "ASCII chart height (rows)")
	disallowPartial = flag.Bool("P", false, "Disallow partial windows at tail")
	binsFlag        = flag.Int("c", 0, "Number of display columns; 0=auto(twidth)")
)

func usageAndExit() {
	fmt.Fprintf(os.Stderr, "Usage: shancat -i [file|-] [-ac|-P|-sw NWINSIZE|-st NSTEP|-acr NROWS|-c NCOLS]\n")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	flag.Parse()
	if *inPath == "" {
		usageAndExit()
	}

	var data []byte
	if *inPath == "-" {
		bytes, err := io.ReadAll(os.Stdin)

		if err != nil {
			log.Fatalf("read stdin: %v", err)
		}

		data = bytes
	} else {
		bytes, err := os.ReadFile(*inPath)

		if err != nil {
			log.Fatalf("read file: %v", err)
		}

		data = bytes
	}

	values := slidingEntropy(data, *wsize, *wstep, *disallowPartial)
	if len(values) == 0 {
		return
	}

	tw, _, _ := getTerminalSize()

	columns := *binsFlag
	if columns <= 0 || columns > tw {
		columns = tw
	}

	if columns <= 0 {
		columns = 80
	}

	bins := binAverage(values, columns)

	if *ascii_mode {
		renderBarsASCII(bins, *height)
		return
	}

	// Create tcell screen only when we're rending via tcell, or it will
	// take over the terminal and clash with ascii chart rendering.
	screen, err := tc.NewScreen()
	if err != nil {
		log.Fatalf("tcell new screen: %v", err)
	}

	if err := screen.Init(); err != nil {
		log.Fatalf("tcell init: %v", err)
	}

	defer screen.Fini()

	screen.Clear()
	screen.EnableMouse()
	screen.EnablePaste()

	// Basic HUD rows reserved at top
	// Will be used later to render metadata, or a minimap, maybe controls/help
	// if I end up adding interactivity.
	hudRows := 0
	// hudRows2 := *height / 2

	renderBinsTCell(screen, bins, hudRows)

	// Event loop to wati for keypress or resize; redraws or quits.
	for {
		tev := <-screen.EventQ()

		switch et := tev.(type) {
		case *tc.EventKey:

			if et.Key() == tc.KeyEscape || et.Key() == tc.KeyCtrlC || et.Str() == "q" {
				return
			}
			// Re-render on space to force refresh
			if et.Str() == " " {
				renderBinsTCell(screen, bins, hudRows)
			}
		case *tc.EventResize:
			screen.Sync()
			// recompute columns from new width and re-bin on-the-fly
			w, _ := screen.Size()
			cols := w
			if cols <= 0 {
				cols = 80
			}
			bins = binAverage(values, cols)
			renderBinsTCell(screen, bins, hudRows)
		}

		// Be friendly (: in case we get flooded with events
		time.Sleep(8 * time.Millisecond)
	}
}
