package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

var PossibleSymmModes = []rune{'a', 'b', 'h', 'v'}
var AddOneTransitions = map[string]int{
	// Horizontal jumps
	"13": 2, "31": 2,
	"46": 5, "64": 5,
	"79": 8, "97": 8,

	// Vertical jumps
	"17": 4, "71": 4,
	"28": 5, "82": 5,
	"39": 6, "93": 6,

	// Diagonal jumps
	"19": 5, "91": 5,
	"37": 5, "73": 5}

var genCmd = flag.NewFlagSet("gen", flag.ExitOnError)
var gMaxLenFlag = genCmd.Int("max-len", 9, "pattern max length from 4 to 9 to generate patterns (ignored if --all is given)")
var gAllFlag = genCmd.Bool("all", false, "generate patterns for all lengths")
var gDrawsPathFlag = genCmd.String("draws-path", "", "dir path to save the pattern generated images (if no given, will not generate images)")

var symmCmd = flag.NewFlagSet("symm", flag.ExitOnError)
var sMaxLenFlag = symmCmd.Int("max-len", 9, "pattern max length from 4 to 9 to find symmetrical patterns (ignored if --all is given)")
var sAllFlag = symmCmd.Bool("all", false, "find symmetrical patterns for all lengths")
var sModeFlag = symmCmd.String("mode", "a", "determines the symmetry mode (\"h\" for horizontal, \"v\" for vertical, \"a\" for any and \"b\" for both)")
var sDrawsPathFlag = symmCmd.String("draws-path", "", "dir path to save the pattern generated images (if no given, will not generate images)")

func mkdirIfNotExists(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		err = os.Mkdir(path, os.ModePerm)
	}
	return err
}

func makeMove(pattern []int, moveTo int) []int {
	curr := pattern[len(pattern)-1]
	moveId := strconv.Itoa(curr) + strconv.Itoa(moveTo)
	if transition, exists := AddOneTransitions[moveId]; exists {
		if !slices.Contains(pattern, transition) {
			pattern = append(pattern, transition)
		}
	}
	return append(pattern, moveTo)
}

func patternKey(p []int) string {
	var b strings.Builder
	for i, v := range p {
		if i > 0 {
			b.WriteByte('-')
		}
		b.WriteByte('0' + byte(v))
	}
	return b.String()
}

func hasDup(p []int) bool {
	seen := make(map[int]struct{}, len(p))
	for _, v := range p {
		if _, ok := seen[v]; ok {
			return true
		}
		seen[v] = struct{}{}
	}
	return false
}

func genPatterns(maxLen int, cbk func(pattern []int)) error {
	seen := make(map[string]struct{})
	for i := 1; i <= 9; i++ {
		start := []int{i}
		genRec(start, maxLen, cbk, seen)
	}
	return nil
}

func genRec(curr []int, maxLen int, cbk func([]int), seen map[string]struct{}) {
	if len(curr) >= 4 && len(curr) <= maxLen {
		key := patternKey(curr)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			p := make([]int, len(curr))
			copy(p, curr)
			cbk(p)
		}
	}
	if len(curr) >= maxLen {
		return
	}
	for next := 1; next <= 9; next++ {
		if slices.Contains(curr, next) {
			continue
		}
		base := make([]int, len(curr))
		copy(base, curr)
		nextPattern := makeMove(base, next)
		if hasDup(nextPattern) {
			continue
		}
		genRec(nextPattern, maxLen, cbk, seen)
	}
}

// returns the x, y coordinates for a given dot number (1-9)
// Layout:
// 1 2 3
// 4 5 6
// 7 8 9
func getCoordinates(dot int) (int, int) {
	row := (dot - 1) / 3
	col := (dot - 1) % 3
	return col, row
}

func drawPattern(pattern []int, path string) error {
	const (
		imgSize   = 400
		margin    = 50
		dotRadius = 10
		lineWidth = 3
		gridSize  = imgSize - 2*margin
		cellSize  = gridSize / 2
	)
	img := image.NewRGBA(image.Rect(0, 0, imgSize, imgSize))
	for y := range imgSize {
		for x := range imgSize {
			img.Set(x, y, color.White)
		}
	}
	for i := 1; i <= 9; i++ {
		col, row := getCoordinates(i)
		cx := margin + col*cellSize
		cy := margin + row*cellSize
		for dy := -dotRadius; dy <= dotRadius; dy++ {
			for dx := -dotRadius; dx <= dotRadius; dx++ {
				if dx*dx+dy*dy <= dotRadius*dotRadius {
					img.Set(cx+dx, cy+dy, color.RGBA{100, 100, 100, 255})
				}
			}
		}
	}
	for i := 0; i < len(pattern)-1; i++ {
		x1, y1 := getCoordinates(pattern[i])
		x2, y2 := getCoordinates(pattern[i+1])

		px1 := margin + x1*cellSize
		py1 := margin + y1*cellSize
		px2 := margin + x2*cellSize
		py2 := margin + y2*cellSize

		drawLine(img, px1, py1, px2, py2, color.RGBA{0, 120, 215, 255}, lineWidth)
	}
	for _, dot := range pattern {
		col, row := getCoordinates(dot)
		cx := margin + col*cellSize
		cy := margin + row*cellSize

		for dy := -dotRadius; dy <= dotRadius; dy++ {
			for dx := -dotRadius; dx <= dotRadius; dx++ {
				if dx*dx+dy*dy <= dotRadius*dotRadius {
					img.Set(cx+dx, cy+dy, color.RGBA{0, 120, 215, 255})
				}
			}
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}

// draws a line with given width using Bresenham's algorithm
func drawLine(img *image.RGBA, x1, y1, x2, y2 int, col color.Color, width int) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 > x2 {
		sx = -1
	}
	sy := 1
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy
	for {
		// Draw thick line by drawing a circle at each point
		for dy := -width / 2; dy <= width/2; dy++ {
			for dx := -width / 2; dx <= width/2; dx++ {
				if dx*dx+dy*dy <= (width/2)*(width/2) {
					img.Set(x1+dx, y1+dy, col)
				}
			}
		}
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func patternIsSymmetric(pattern []int, mode rune) bool {
	// Horizontal symmetry: reflect across vertical center line
	// 1->3, 2->2, 3->1, 4->6, 5->5, 6->4, 7->9, 8->8, 9->7
	hReflect := map[int]int{1: 3, 2: 2, 3: 1, 4: 6, 5: 5, 6: 4, 7: 9, 8: 8, 9: 7}

	// Vertical symmetry: reflect across horizontal center line
	// 1->7, 2->8, 3->9, 4->4, 5->5, 6->6, 7->1, 8->2, 9->3
	vReflect := map[int]int{1: 7, 2: 8, 3: 9, 4: 4, 5: 5, 6: 6, 7: 1, 8: 2, 9: 3}

	checkSymmetry := func(reflectMap map[int]int) bool {
		n := len(pattern)
		for i := range n {
			reflected := reflectMap[pattern[i]]
			if reflected != pattern[n-1-i] {
				return false
			}
		}
		return true
	}
	switch mode {
	case 'h':
		return checkSymmetry(hReflect)
	case 'v':
		return checkSymmetry(vReflect)
	case 'b':
		return checkSymmetry(hReflect) && checkSymmetry(vReflect)
	case 'a':
		return checkSymmetry(hReflect) || checkSymmetry(vReflect)
	default:
		return false
	}
}

func generatePatterns(maxLen int, makeDraws bool, drawsPath string, output os.File) error {
	actOnNewPattern := func(p []int) {
		pStr := patternKey(p)
		fmt.Fprintln(&output, pStr)
		if makeDraws {
			if err := drawPattern(p, drawsPath+"/"+pStr+".png"); err != nil {
				log.Fatalf("%v\n", err)
			}
		}
	}
	return genPatterns(maxLen, actOnNewPattern)
}

func findSymmetricals(maxLen int, mode rune, makeDraws bool, drawsPath string, output os.File) error {
	actOnNewPattern := func(p []int) {
		if patternIsSymmetric(p, mode) {
			pStr := patternKey(p)
			fmt.Fprintln(&output, pStr)
			if makeDraws {
				if err := drawPattern(p, drawsPath+"/"+pStr+".png"); err != nil {
					log.Fatalf("%v\n", err)
				}
			}
		}
	}
	return genPatterns(maxLen, actOnNewPattern)
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalln("expected 'gen' or 'symm' subcommands")
	}

	var err error = nil

	switch os.Args[1] {
	case "gen":
		genCmd.Parse(os.Args[2:])
		if *gAllFlag {
			*gMaxLenFlag = 9
		}
		if *gMaxLenFlag > 9 || *gMaxLenFlag < 4 {
			log.Fatalln("Invalid value set to the flag 'len', it must be between 4 and 9.")
		}
		if *gDrawsPathFlag != "" {
			if err = mkdirIfNotExists(*gDrawsPathFlag); err != nil {
				log.Fatalf("Error identifying or creating dir: %v\n", err)
			}
		}
		err = generatePatterns(*gMaxLenFlag, *gDrawsPathFlag != "", *gDrawsPathFlag,
			*os.Stdout)
	case "symm":
		symmCmd.Parse(os.Args[2:])
		if *sAllFlag {
			*sMaxLenFlag = 9
		}
		if *sMaxLenFlag > 9 || *sMaxLenFlag < 4 {
			log.Fatalln("Invalid value set to the flag 'len', it must be between 4 and 9.")
		}
		symmMode := []rune(strings.ToLower(*sModeFlag))[0]
		if !slices.Contains(PossibleSymmModes, symmMode) {
			log.Fatalln("Invalid mode for symmetry checking. Possible values: a, b, h, v.")
		}
		if *sDrawsPathFlag != "" {
			if err = mkdirIfNotExists(*sDrawsPathFlag); err != nil {
				log.Fatalf("Error identifying or creating dir: %v\n", err)
			}
		}
		err = findSymmetricals(*sMaxLenFlag, symmMode, *sDrawsPathFlag != "",
			*sDrawsPathFlag, *os.Stdout)
	default:
		log.Fatalln("expected 'gen' or 'symm' subcommands")
	}

	if err != nil {
		log.Fatalf("An error happened: %v\n", err)
	}
}
