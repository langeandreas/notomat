package main

import (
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

const (
	windowWidth  = 800
	windowHeight = 420
	// Notes may cover at most this fraction of the maximized window.
	maxImageFraction = 0.5
)

type note struct {
	name  string
	image *ebiten.Image
}

type game struct {
	note       note
	difficulty *difficulty
	endless    bool
	remaining  []string
	completed  bool
	width      int
	height     int
}

func newGame() *game {
	return &game{endless: true, width: windowWidth, height: windowHeight}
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
	if !g.endless {
		paths, err := notePaths(noteAssets, "violin_and_bass_notes", level)
		if err != nil {
			return err
		}
		rand.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
		if len(paths) > 1 && paths[0] == filepath.ToSlash(filepath.Join("violin_and_bass_notes", g.note.name)) {
			j := 1 + rand.IntN(len(paths)-1)
			paths[0], paths[j] = paths[j], paths[0]
		}
		g.remaining = paths
	}
	g.completed = false
	return g.sampleNote(level)
}

func (g *game) sampleNote(level difficulty) error {
	var img image.Image
	var name string
	var err error
	if g.endless {
		img, name, err = loadRandomNote(noteAssets, "violin_and_bass_notes", level, g.note.name)
	} else {
		if len(g.remaining) == 0 {
			if g.note.image != nil {
				g.note.image.Deallocate()
				g.note.image = nil
			}
			g.completed = true
			return nil
		}
		img, name, err = loadNote(noteAssets, "violin_and_bass_notes", g.remaining[0])
	}
	if err != nil {
		return err
	}
	if !g.endless {
		g.remaining = g.remaining[1:]
	}
	next := note{name: name, image: ebiten.NewImageFromImage(img)}
	if g.note.image != nil {
		g.note.image.Deallocate()
	}
	g.note = next
	g.difficulty = &level
	return nil
}

func (g *game) showDifficultySelection() {
	if g.note.image != nil {
		g.note.image.Deallocate()
		g.note.image = nil
	}
	g.difficulty = nil
	g.remaining = nil
	g.completed = false
}

func (g *game) difficultyButton(index int) image.Rectangle {
	y := 110 + index*50
	return image.Rect(240, y, 560, y+40).Add(g.menuOffset())
}

func (g *game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	if g.difficulty == nil {
		if cursor.In(endlessCheckbox.Add(g.menuOffset())) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
				g.endless = !g.endless
				return nil
			}
		}
		for i, level := range difficulties {
			if cursor.In(g.difficultyButton(i)) {
				ebiten.SetCursorShape(ebiten.CursorShapePointer)
				if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
					return g.startSession(level)
				}
			}
		}
		return nil
	}
	if g.completed {
		if cursor.In(completionBackButton.Add(g.menuOffset())) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
				g.showDifficultySelection()
			}
		}
		return nil
	}
	if cursor.In(g.backButton()) {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.showDifficultySelection()
			return nil
		}
	}
	hovered := cursor.In(g.sampleButton())
	if hovered {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		(hovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)) {
		return g.sampleNote(*g.difficulty)
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 30, G: 34, B: 44, A: 255})
	drawText(screen, "Notomat", 60, 30, 28)
	offset := g.menuOffset()
	if g.difficulty == nil {
		drawText(screen, "Choose a difficulty to start", float64(offset.X+240), float64(offset.Y+76), 16)
		for i, level := range difficulties {
			drawButton(screen, g.difficultyButton(i), level.name+" - "+level.rangeLabel)
		}
		checkbox := endlessCheckbox.Add(offset)
		vector.FillRect(screen, float32(checkbox.Min.X), float32(checkbox.Min.Y),
			20, 20, color.White, false)
		if g.endless {
			vector.FillRect(screen, float32(checkbox.Min.X+4), float32(checkbox.Min.Y+4),
				12, 12, color.RGBA{R: 52, G: 100, B: 170, A: 255}, false)
		}
		drawText(screen, "Endless Mode", float64(checkbox.Min.X+30), float64(checkbox.Min.Y), 16)
		return
	}
	drawText(screen, g.difficulty.name+" - "+g.difficulty.rangeLabel, float64(g.width-280), 40, 16)
	if g.completed {
		drawCenteredText(screen, "good job", image.Rect(240, 150, 560, 190).Add(offset), 28)
		drawCenteredText(screen, "You have seen every note in this difficulty.", image.Rect(60, 195, 740, 225).Add(offset), 16)
		drawButton(screen, completionBackButton.Add(offset), "Back to difficulty selection")
		return
	}

	panel := g.notePanel()
	vector.FillRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.White, false)
	bounds := g.note.image.Bounds()
	maxWidth, maxHeight := ebiten.Monitor().Size()
	scale := noteImageScale(panel, bounds.Dx(), bounds.Dy(), maxWidth, maxHeight)
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(
		float64(panel.Min.X)+(float64(panel.Dx())-float64(bounds.Dx())*scale)/2,
		float64(panel.Min.Y)+(float64(panel.Dy())-float64(bounds.Dy())*scale)/2,
	)
	screen.DrawImage(g.note.image, options)
	drawButton(screen, g.backButton(), "Back")
	drawButton(screen, g.sampleButton(), "New image [Space]")
}

func drawButton(screen *ebiten.Image, bounds image.Rectangle, label string) {
	buttonColor := color.RGBA{R: 52, G: 100, B: 170, A: 255}
	x, y := ebiten.CursorPosition()
	if image.Pt(x, y).In(bounds) {
		buttonColor = color.RGBA{R: 68, G: 122, B: 198, A: 255}
	}
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y),
		float32(bounds.Dx()), float32(bounds.Dy()), buttonColor, false)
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
