package main

import (
	"image"
	"log"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var img *ebiten.Image
var columns [64]*ebiten.Image
var cur_indexes [64]int
var i1 int = 0
var swapped, finished bool = false, false

func init() {
	var err error
	img, _, err = ebitenutil.NewImageFromFile("res/mara.png")
	if err != nil {
		log.Fatal(err)
	}

	cur_indexes = [64]int(rand.Perm(64))

	for i := range 64 {
		columns[i] = ebiten.NewImageFromImage(img.SubImage(image.Rect(10*i, 0, 10*i+10, 640)))
	}
}

func bubbleStep() {
	if i1 >= len(cur_indexes)-1 {
		if !swapped {
			finished = true
		}
		swapped = false
		i1 = 0
	}
	if cur_indexes[i1] > cur_indexes[i1+1] {
		cur_indexes[i1], cur_indexes[i1+1] = cur_indexes[i1+1], cur_indexes[i1]
		swapped = true
	}
	i1++
}

type Game struct{}

func (g *Game) Update() error {
	if !finished {
		bubbleStep()
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	for i := range columns {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(i)*10, 0)

		screen.DrawImage(columns[cur_indexes[i]], op)
	}
	ebitenutil.DebugPrint(screen, strconv.FormatFloat(ebiten.ActualFPS(), 'f', 3, 64))
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 640
}

func main() {
	ebiten.SetWindowSize(640, 640)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
