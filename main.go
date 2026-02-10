package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	rows          = 5
	cols          = 22
	maxCharLength = rows * cols
	screenWidth   = 2000
	screenHeight  = 1080
	// The sequence of characters on your physical board
	charSet  = " ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	flipTick = 5 // How many frames to wait between flips (60fps / 10 = 6 flips per sec)
	flapWidth  = 80
	flapHeight = 120
	margin     = 20
)

// The Flap feels a bit weird? Not sure
type Flap struct {
	currentIdx int
	targetIdx  int
	tickCount  int
}

func NewFlap() *Flap {
	return &Flap{currentIdx: 0}
}

// What we want to achieve is a simulation of a split flap display

// Build the final grid
/*
									BOARD
	  1, 2, 3, 4, 5, 6, 7, 8, 9,10,11,12,13,14,15,16,17,18,19,20,21,22,23
	[[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[]] 1
	[[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[]] 2
	[[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[]] 3
	[[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[]] 4
	[[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[],[]] 5
*/
type Board struct {
	grid [rows][cols]*Flap
}

func NewBoard() *Board {
	b := &Board{}
	for r := range rows {
		for c := range cols {
			b.grid[r][c] = &Flap{}
		}
	}
	return b
}


func (f *Flap) update() {
	if f.currentIdx == f.targetIdx {
		return
	}

	f.tickCount++
	if f.tickCount >= flipTick {
		// Increment index (looping back to 0 at the end)
		f.currentIdx = (f.currentIdx + 1) % len(charSet)
		f.tickCount = 0
	}
}

type Game struct {
	board    *Board
	fontFace *text.GoTextFace
}

// FInding what the target index is for the flap
func findTargetIdx(char rune) int {
	idx := strings.IndexRune(charSet, char)
	if idx == -1 {
		return 0
	}
	return idx
}

// We need ways to upgrade the flaps in rows and cols
// Unsure of return value yet
func (b *Board) SetMessage(input string) error {
	if len(input) > maxCharLength {
		return fmt.Errorf("text is too long to fit into display")
	}
	input = strings.TrimSpace(input)
	if len(input) <= cols {
		// We put it in row 3 (index 2) in the middle is possible
		b.SetTextCentered(2, input)
	} else if len(input) <= maxCharLength {
		return fmt.Errorf("not yet implented to have it split over multiple lines")
		//... not yet implemented
	}

	return nil
}

func (b *Board) IsBusy() bool {
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if b.grid[r][c].currentIdx != b.grid[r][c].targetIdx {
				return true
			}
		}
	}
	return false
}

func (b *Board) SetTextCentered(row int, input string) error {
	// Check if it even would fit in the display
	input = strings.ToUpper(input)
	startCol := (cols - len(input)) / 2
	//endCol := cols + startCol
	for c := range cols {
		var targetChar rune
		//fmt.Println("COL: ", c)
		// Need to check if we are inside the range
		if c >= startCol && c < startCol+len(input) {
			targetChar = rune(input[c-startCol])
		} else {
			targetChar = ' '
		}
		//fmt.Println("TargetChar: ", targetChar)
		//fmt.Println("Index: ", findTargetIdx(targetChar))
		b.grid[row][c].targetIdx = findTargetIdx(targetChar)
	}
	/*
		Example: We will get 'This is a test string' as input
		Return:	 If it fits into one row => put it in the middle (for now)
	*/
	return nil
}

func (g *Game) Update() error {
	for r := range rows {
		for c := range cols {
			g.board.grid[r][c].update()
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		err := g.board.SetMessage("GO IS AWESOME")
		if err != nil {
			fmt.Println(err)
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyL) {
		err := g.board.SetMessage("")
		if err != nil {
			fmt.Println(err)
		}
	}


	// Logic to change target letter for testing
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// p := screen.Bounds().Size()
	// sw, sh := p.X, p.Y
	// We no longer need sw, sh := screen.Size() because 
	// the screen size is now EXACTLY what we defined in Layout.
	
	padding := float32(flapWidth) * 0.1
	g.fontFace.Size = flapHeight * 0.75
	statusColor := color.RGBA{0, 255, 0, 255} // Green
	statusText := "READY"

	if g.board.IsBusy() {
		statusColor = color.RGBA{255, 165, 0, 255} // Orange/Yellow
		statusText = "BUSY..."
	}

	// Draw a small indicator in the top margin
	vector.FillRect(screen, 10, 5, 10, 10, statusColor, false)
	ebitenutil.DebugPrintAt(screen, statusText, 25, 2)

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			// Positions are now fixed relative to our board size
			x := margin + float32(c*flapWidth)
			y := margin + float32(r*flapHeight)
			
			rectW := float32(flapWidth) - padding
			rectH := float32(flapHeight) - padding

			// 1. 3D Shading Effect (Top/Bottom)
			// Bottom Half (Darker)
			vector.FillRect(screen, x, y, rectW, rectH, color.RGBA{15, 15, 15, 255}, false)
			// Top Half (Slightly Lighter)
			vector.FillRect(screen, x, y, rectW, rectH/2, color.RGBA{25, 25, 25, 255}, false)

			// 2. Text
			char := string(charSet[g.board.grid[r][c].currentIdx])
			op := &text.DrawOptions{}
			op.ColorScale.ScaleWithColor(color.White)
			op.PrimaryAlign = text.AlignCenter
			op.SecondaryAlign = text.AlignCenter
			op.GeoM.Translate(float64(x + rectW/2), float64(y + rectH/2))
			text.Draw(screen, char, g.fontFace, op)

			// 3. The Hinge (Split Line)
			midY := y + (rectH / 2)
			vector.StrokeLine(screen, x, midY, x+rectW, midY, 1, color.Black, false)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	totalW := (cols * flapWidth) + (margin * 2)
	totalH := (rows * flapHeight) + (margin * 2)
	return int(totalW), int(totalH)
}

func main() {
	// Load font ONCE
	s, _ := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))

	game := &Game{
		board: NewBoard(),
		fontFace: &text.GoTextFace{
			Source: s,
			Size:   100, // Adjust size to fit your boxes
		},
	}
	w := (cols * flapWidth) + (margin * 2)
	h := (rows * flapHeight) + (margin * 2)
	ebiten.SetWindowSize(game.Layout(w,h))
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
