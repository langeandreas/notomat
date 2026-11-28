package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var endlessCheckbox = image.Rect(240, 365, 400, 389)
var completionBackButton = image.Rect(240, 240, 560, 280)

var (
	buttonColor      = color.RGBA{R: 52, G: 100, B: 170, A: 255}
	buttonHoverColor = color.RGBA{R: 68, G: 122, B: 198, A: 255}
	tabColor         = color.RGBA{R: 44, G: 50, B: 64, A: 255}
	tabHoverColor    = color.RGBA{R: 60, G: 68, B: 86, A: 255}
)

const (
	windowWidth  = 800
	windowHeight = 420
	// Images may cover at most this fraction of the maximized window.
	maxImageFraction = 0.5
)

type shownImage struct {
	name  string
	image *ebiten.Image
}

type game struct {
	current    shownImage
	difficulty *difficulty
	tab        tab
	endless    [tabCount]bool
	remaining  []string
	completed  bool
	width      int
	height     int
}

func newGame() *game {
	return &game{endless: [tabCount]bool{true, true}, width: windowWidth, height: windowHeight}
}

// Menu screens keep their fixed design and are centered in larger windows.
func (g *game) menuOffset() image.Point {
	return image.Pt(max(0, (g.width-windowWidth)/2), max(0, (g.height-windowHeight)/2))
}

func (g *game) sampleButton() image.Rectangle {
	return image.Rect(g.width-280, g.height-50, g.width-60, g.height-14)
}

func (g *game) backButton() image.Rectangle {
	return image.Rect(g.width-480, g.height-50, g.width-320, g.height-14)
}

func (g *game) notePanel() image.Rectangle {
	return image.Rect(60, 90, g.width-60, g.height-90)
}

func (g *game) tabButton(t tab) image.Rectangle {
	x := 240 + int(t)*165
	return image.Rect(x, 28, x+155, 60).Add(g.menuOffset())
}

func (g *game) levels() []difficulty {
	if g.tab == rhythmsTab {
		return rhythmDifficulties
	}
	return difficulties
}

// noteImageScale fits the image into the panel and caps it at half of the maximum window size.
func noteImageScale(panel image.Rectangle, imageWidth, imageHeight, maxWindowWidth, maxWindowHeight int) float64 {
	scale := math.Min(float64(panel.Dx()-20)/float64(imageWidth), float64(panel.Dy()-20)/float64(imageHeight))
	if maxWindowWidth > 0 && maxWindowHeight > 0 {
		scale = math.Min(scale, math.Min(
			maxImageFraction*float64(maxWindowWidth)/float64(imageWidth),
			maxImageFraction*float64(maxWindowHeight)/float64(imageHeight),
		))
	}
	return math.Max(scale, 0)
}

func (g *game) startSession(level difficulty) error {
	if !g.endless[level.tab] {
		paths, err := levelPaths(imageAssets, level.root(), level)
		if err != nil {
			return err
		}
		rand.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
		if len(paths) > 1 && paths[0] == filepath.ToSlash(filepath.Join(level.root(), g.current.name)) {
			j := 1 + rand.IntN(len(paths)-1)
			paths[0], paths[j] = paths[j], paths[0]
		}
		g.remaining = paths
	}
	g.completed = false
	return g.sampleImage(level)
}

func (g *game) sampleImage(level difficulty) error {
	var img image.Image
	var name string
	var err error
	endless := g.endless[level.tab]
	if endless {
		img, name, err = loadRandomImage(imageAssets, level.root(), level, g.current.name)
	} else {
		if len(g.remaining) == 0 {
			if g.current.image != nil {
				g.current.image.Deallocate()
				g.current.image = nil
			}
			g.completed = true
			return nil
		}
		img, name, err = loadImage(imageAssets, level.root(), g.remaining[0])
	}
	if err != nil {
		return err
	}
	if !endless {
		g.remaining = g.remaining[1:]
	}
	next := shownImage{name: name, image: ebiten.NewImageFromImage(img)}
	if g.current.image != nil {
		g.current.image.Deallocate()
	}
	g.current = next
	g.difficulty = &level
	return nil
}

// showDifficultySelection returns to the selection page of the tab the session came from.
func (g *game) showDifficultySelection() {
	if g.current.image != nil {
		g.current.image.Deallocate()
		g.current.image = nil
	}
	if g.difficulty != nil {
		g.tab = g.difficulty.tab
	}
	g.difficulty = nil
	g.remaining = nil
	g.completed = false
}

func (g *game) difficultyButton(index int) image.Rectangle {
	y := 110 + index*50
	return image.Rect(240, y, 560, y+40).Add(g.menuOffset())
}

func (g *game) sessionLabel() string {
	if g.difficulty.tab == rhythmsTab {
		return tabNames[rhythmsTab] + " - " + g.difficulty.name
	}
	return g.difficulty.label()
}

func (g *game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	if g.difficulty == nil {
		for t := tab(0); t < tabCount; t++ {
			if cursor.In(g.tabButton(t)) && t != g.tab {
				ebiten.SetCursorShape(ebiten.CursorShapePointer)
				if clicked {
					g.tab = t
					return nil
				}
			}
		}
		if cursor.In(endlessCheckbox.Add(g.menuOffset())) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if clicked {
				g.endless[g.tab] = !g.endless[g.tab]
				return nil
			}
		}
		for i, level := range g.levels() {
			if cursor.In(g.difficultyButton(i)) {
				ebiten.SetCursorShape(ebiten.CursorShapePointer)
				if clicked {
					return g.startSession(level)
				}
			}
		}
		return nil
	}
	if g.completed {
		if cursor.In(completionBackButton.Add(g.menuOffset())) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if clicked {
				g.showDifficultySelection()
			}
		}
		return nil
	}
	if cursor.In(g.backButton()) {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
		if clicked {
			g.showDifficultySelection()
			return nil
		}
	}
	hovered := cursor.In(g.sampleButton())
	if hovered {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || (hovered && clicked) {
		return g.sampleImage(*g.difficulty)
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 30, G: 34, B: 44, A: 255})
	drawText(screen, "Notomat", 60, 30, 28)
	offset := g.menuOffset()
	if g.difficulty == nil {
		for t := tab(0); t < tabCount; t++ {
			drawTab(screen, g.tabButton(t), tabNames[t], t == g.tab)
		}
		drawText(screen, "Choose a difficulty to start", float64(offset.X+240), float64(offset.Y+76), 16)
		for i, level := range g.levels() {
			drawButton(screen, g.difficultyButton(i), level.label())
		}
		checkbox := endlessCheckbox.Add(offset)
		vector.FillRect(screen, float32(checkbox.Min.X), float32(checkbox.Min.Y),
			20, 20, color.White, false)
		if g.endless[g.tab] {
			vector.FillRect(screen, float32(checkbox.Min.X+4), float32(checkbox.Min.Y+4),
				12, 12, buttonColor, false)
		}
		drawText(screen, "Endless Mode", float64(checkbox.Min.X+30), float64(checkbox.Min.Y), 16)
		return
	}
	drawText(screen, g.sessionLabel(), float64(g.width-280), 40, 16)
	if g.completed {
		drawCenteredText(screen, "good job", image.Rect(240, 150, 560, 190).Add(offset), 28)
		drawCenteredText(screen, fmt.Sprintf("You have seen every %s in this difficulty.", g.difficulty.kind()),
			image.Rect(60, 195, 740, 225).Add(offset), 16)
		drawButton(screen, completionBackButton.Add(offset), "Back to difficulty selection")
		return
	}

	panel := g.notePanel()
	vector.FillRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.White, false)
	bounds := g.current.image.Bounds()
	maxWidth, maxHeight := ebiten.Monitor().Size()
	scale := noteImageScale(panel, bounds.Dx(), bounds.Dy(), maxWidth, maxHeight)
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(
		float64(panel.Min.X)+(float64(panel.Dx())-float64(bounds.Dx())*scale)/2,
		float64(panel.Min.Y)+(float64(panel.Dy())-float64(bounds.Dy())*scale)/2,
	)
	screen.DrawImage(g.current.image, options)
	drawButton(screen, g.backButton(), "Back")
	drawButton(screen, g.sampleButton(), "New image [Space]")
}

func isHovered(bounds image.Rectangle) bool {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y).In(bounds)
}

func drawButton(screen *ebiten.Image, bounds image.Rectangle, label string) {
	fill := buttonColor
	if isHovered(bounds) {
		fill = buttonHoverColor
	}
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y),
		float32(bounds.Dx()), float32(bounds.Dy()), fill, false)
	drawCenteredText(screen, label, bounds, 16)
}

func drawTab(screen *ebiten.Image, bounds image.Rectangle, label string, active bool) {
	fill := tabColor
	switch {
	case active:
		fill = buttonColor
	case isHovered(bounds):
		fill = tabHoverColor
	}
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y),
		float32(bounds.Dx()), float32(bounds.Dy()), fill, false)
	if active {
		vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Max.Y-3),
			float32(bounds.Dx()), 3, color.White, false)
	}
	drawCenteredText(screen, label, bounds, 16)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.width = max(outsideWidth, windowWidth)
	g.height = max(outsideHeight, windowHeight)
	return g.width, g.height
}

func main() {
	if fontError != nil {
		reportError(fontError)
		return
	}
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowSizeLimits(windowWidth, windowHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Notomat")
	if err := ebiten.RunGame(newGame()); err != nil {
		reportError(err)
	}
}
