package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRandomNoteNestedImage(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "bass_clef_A1-B3")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bass_G3.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 114, 182))); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	// Invalid overview data must never be selected or decoded.
	if err := os.WriteFile(filepath.Join(root, "overview.png"), []byte("overview"), 0644); err != nil {
		t.Fatal(err)
	}

	img, name, err := loadRandomImage(os.DirFS(root), ".", difficulties[4], "")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("bass_clef_A1-B3", "bass_G3.png"); name != want {
		t.Fatalf("name = %q, want %q", name, want)
	}
	if img.Bounds().Dx() != 114 || img.Bounds().Dy() != 182 {
		t.Fatalf("unexpected image dimensions: %v", img.Bounds())
	}
	if _, _, err := loadRandomImage(os.DirFS(root), ".", difficulties[4], name); err == nil || !strings.Contains(err.Error(), "no alternative note PNG images") {
		t.Fatalf("error = %v, want no alternative notes", err)
	}
}

func TestLoadRandomNoteErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		file string
		want string
	}{
		{name: "missing directory", want: "scan note images"},
		{name: "empty directory", want: "no note PNG images"},
		{name: "overview only", file: "overview.png", want: "no note PNG images"},
		{name: "invalid note", file: "bass_G3.png", want: "decode image"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.name == "missing directory" {
				root = filepath.Join(root, "missing")
			}
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(root, tc.file), []byte("invalid PNG"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			img, name, err := loadRandomImage(os.DirFS(root), ".", difficulties[4], "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if img != nil || name != "" {
				t.Fatal("failed load returned an image or name")
			}
		})
	}
}

func TestParsePitchOctaveOrder(t *testing.T) {
	sequence := []string{"F3", "G3", "A3", "B3", "C4", "D4", "E4", "F4", "G4"}
	previous := -1
	for _, name := range sequence {
		pitch, err := parsePitch(name)
		if err != nil {
			t.Fatal(err)
		}
		if previous >= 0 && pitch != previous+1 {
			t.Fatalf("%s has pitch %d, want %d", name, pitch, previous+1)
		}
		previous = pitch
	}
	b4, _ := parsePitch("B4")
	c5, _ := parsePitch("C5")
	if c5 != b4+1 {
		t.Fatal("B4 must be followed by C5")
	}
	for _, name := range []string{"", "C", "H4", "C-1", "C10", "C#4"} {
		if _, err := parsePitch(name); err == nil {
			t.Fatalf("accepted invalid pitch %q", name)
		}
	}
}

func TestDifficultyDatasetRanges(t *testing.T) {
	for i, tc := range []struct {
		count int
		min   int
		max   int
	}{
		{count: 9, min: 41, max: 55},
		{count: 15, min: 36, max: 60},
		{count: 23, min: 29, max: 67},
		{count: 29, min: 24, max: 72},
		{count: 33, min: 21, max: 76},
	} {
		t.Run(difficulties[i].name, func(t *testing.T) {
			paths, err := notePaths(imageAssets, "violin_and_bass_notes", difficulties[i])
			if err != nil {
				t.Fatal(err)
			}
			if len(paths) != tc.count {
				t.Fatalf("got %d images, want %d", len(paths), tc.count)
			}
			seen := make(map[int]bool)
			for _, path := range paths {
				stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
				pitch := stem[strings.LastIndexByte(stem, '_')+1:]
				// Independent chromatic ordering verifies the natural-note filter.
				offsets := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}
				value := int(pitch[1]-'0')*12 + offsets[pitch[0]]
				if value < tc.min || value > tc.max {
					t.Fatalf("out-of-range image: %s", path)
				}
				seen[value] = true
			}
			if !seen[tc.min] || !seen[tc.max] {
				t.Fatal("inclusive range endpoints are missing")
			}
		})
	}
}

func TestDifficultyWithNoMatchingImages(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bass_A1.png"), []byte("not decoded"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadRandomImage(os.DirFS(root), ".", difficulties[0], ""); err == nil || !strings.Contains(err.Error(), "no note PNG images") {
		t.Fatalf("error = %v, want no matching notes", err)
	}
}

func TestGameRetainsSelectedDifficulty(t *testing.T) {
	for _, level := range difficulties {
		t.Run(level.name, func(t *testing.T) {
			g := newGame()
			if g.difficulty != nil || g.current.image != nil {
				t.Fatal("game should start on the difficulty screen")
			}
			if err := g.sampleImage(level); err != nil {
				t.Fatal(err)
			}
			defer func() { g.current.image.Deallocate() }()
			for i := 0; i < 25; i++ {
				previous := g.current.name
				if err := g.sampleImage(*g.difficulty); err != nil {
					t.Fatal(err)
				}
				if g.current.name == previous {
					t.Fatalf("repeated note %q", previous)
				}
			}
			if *g.difficulty != level {
				t.Fatal("resampling changed the selected difficulty")
			}
			paths, err := notePaths(imageAssets, "violin_and_bass_notes", level)
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range paths {
				name, err := filepath.Rel("violin_and_bass_notes", path)
				if err != nil {
					t.Fatal(err)
				}
				if g.current.name == name {
					return
				}
			}
			t.Fatalf("displayed image %q is not eligible for %s", g.current.name, level.name)
		})
	}
}

func TestLoadRandomNoteExcludesPrevious(t *testing.T) {
	root := t.TempDir()
	names := []string{"bass_C3.png", "bass_D3.png"}
	for _, name := range names {
		file, err := os.Create(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for i, previous := range names {
		_, name, err := loadRandomImage(os.DirFS(root), ".", difficulties[1], previous)
		if err != nil {
			t.Fatal(err)
		}
		if want := names[1-i]; name != want {
			t.Fatalf("after %q got %q, want %q", previous, name, want)
		}
	}
	if _, _, err := loadRandomImage(os.DirFS(root), ".", difficulties[1], "bass_E3.png"); err != nil {
		t.Fatalf("unavailable previous note should not prevent sampling: %v", err)
	}
}

func TestGameBackToDifficultySelection(t *testing.T) {
	g := newGame()
	if err := g.sampleImage(difficulties[0]); err != nil {
		t.Fatal(err)
	}
	defer func() { g.showDifficultySelection() }()
	previous := g.current.name

	g.showDifficultySelection()
	if g.difficulty != nil || g.current.image != nil {
		t.Fatal("Back should return to difficulty selection and release the image")
	}
	if err := g.sampleImage(difficulties[1]); err != nil {
		t.Fatal(err)
	}
	if g.difficulty == nil || *g.difficulty != difficulties[1] || g.current.image == nil {
		t.Fatal("selecting a new difficulty should resume displaying notes")
	}
	if g.current.name == previous {
		t.Fatal("changing difficulty should not repeat the last displayed note")
	}
}

func TestFiniteSessionShowsEveryNoteOnce(t *testing.T) {
	for _, level := range difficulties {
		t.Run(level.name, func(t *testing.T) {
			g := newGame()
			g.endless[notesTab] = false
			defer g.showDifficultySelection()
			paths, err := notePaths(imageAssets, "violin_and_bass_notes", level)
			if err != nil {
				t.Fatal(err)
			}
			expected := make(map[string]bool)
			for _, path := range paths {
				name, err := filepath.Rel("violin_and_bass_notes", path)
				if err != nil {
					t.Fatal(err)
				}
				expected[name] = true
			}
			if err := g.startSession(level); err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]bool)
			for i := 0; i < len(paths); i++ {
				if g.completed || g.current.image == nil {
					t.Fatalf("session completed before note %d was viewed", i+1)
				}
				if !expected[g.current.name] || seen[g.current.name] {
					t.Fatalf("unexpected or repeated note %q", g.current.name)
				}
				seen[g.current.name] = true
				if len(g.remaining) != len(paths)-i-1 {
					t.Fatal("remaining collection did not advance exactly once")
				}
				if i < len(paths)-1 {
					if err := g.sampleImage(level); err != nil {
						t.Fatal(err)
					}
				}
			}
			last := g.current.name
			if err := g.sampleImage(level); err != nil {
				t.Fatal(err)
			}
			if !g.completed || g.current.image != nil || g.difficulty == nil {
				t.Fatal("advancing past the final note should show completion")
			}

			g.showDifficultySelection()
			if g.completed || g.remaining != nil || g.difficulty != nil || g.endless[notesTab] {
				t.Fatal("Back should reset the session but preserve finite mode")
			}
			if err := g.startSession(level); err != nil {
				t.Fatal(err)
			}
			if g.completed || len(g.remaining) != len(paths)-1 || g.current.image == nil {
				t.Fatal("new session did not reset the collection")
			}
			if g.current.name == last {
				t.Fatal("new session repeated the last displayed note")
			}
		})
	}
}

func TestFiniteSessionLoadFailureDoesNotConsumeNote(t *testing.T) {
	g := newGame()
	g.endless[notesTab] = false
	if err := g.startSession(difficulties[0]); err != nil {
		t.Fatal(err)
	}
	defer g.showDifficultySelection()
	previous := g.current
	missing := filepath.Join(t.TempDir(), "missing.png")
	g.remaining = []string{missing}
	if err := g.sampleImage(difficulties[0]); err == nil {
		t.Fatal("expected image-loading error")
	}
	if g.current != previous || g.completed || len(g.remaining) != 1 || g.remaining[0] != missing {
		t.Fatal("failed load changed the displayed note or consumed the pending note")
	}
}

func TestEmbeddedAssetsWorkOutsideProjectDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	g := newGame()
	defer g.showDifficultySelection()
	if err := g.startSession(difficulties[0]); err != nil {
		t.Fatalf("load bundled image outside project: %v", err)
	}
	g.showDifficultySelection()
	g.endless[notesTab] = false
	if err := g.startSession(difficulties[1]); err != nil {
		t.Fatalf("start finite session outside project: %v", err)
	}
	if err := g.sampleImage(difficulties[1]); err != nil {
		t.Fatalf("load next bundled image outside project: %v", err)
	}
}

func TestNoteImageScaleCapsAtHalfMaximumWindow(t *testing.T) {
	small := image.Rect(60, 90, 740, 330)
	if got := noteImageScale(small, 114, 182, 1920, 1080); got != 220.0/182 {
		t.Fatalf("small window scale = %v, want panel fit", got)
	}
	maximized := image.Rect(60, 90, 1860, 990)
	got := noteImageScale(maximized, 114, 182, 1920, 1080)
	if want := 540.0 / 182; got != want {
		t.Fatalf("maximized scale = %v, want %v", got, want)
	}
	if h := 182 * got; h > 1080*maxImageFraction+1e-9 {
		t.Fatalf("image height %v exceeds half of maximum window", h)
	}
	if got := noteImageScale(maximized, 114, 182, 0, 0); got != 880.0/182 {
		t.Fatalf("unknown monitor scale = %v, want panel fit", got)
	}
}

func TestLayoutTracksWindowSize(t *testing.T) {
	g := newGame()
	if w, h := g.Layout(1920, 1080); w != 1920 || h != 1080 {
		t.Fatalf("layout = %dx%d", w, h)
	}
	if b := g.sampleButton(); b.Max.X != 1860 || b.Max.Y != 1066 {
		t.Fatalf("sample button not anchored to window: %v", b)
	}
	if b := g.difficultyButton(0); b.Min != image.Pt(800, 440) {
		t.Fatalf("difficulty menu not centered: %v", b)
	}
	if w, h := g.Layout(400, 200); w != windowWidth || h != windowHeight {
		t.Fatalf("layout below minimum = %dx%d", w, h)
	}
}

func TestRhythmDifficultiesCountEmbeddedImages(t *testing.T) {
	want := map[string]int{"Easy": 18, "Medium": 15, "Hard": 14}
	if len(rhythmDifficulties) != len(want) {
		t.Fatalf("got %d rhythm difficulties, want %d", len(rhythmDifficulties), len(want))
	}
	for _, level := range rhythmDifficulties {
		paths, err := rhythmPaths(imageAssets, rhythmRoot, level)
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) != want[level.name] {
			t.Fatalf("%s: got %d rhythms, want %d", level.name, len(paths), want[level.name])
		}
		if label := fmt.Sprintf("%s - %d rhythms", level.name, want[level.name]); level.label() != label {
			t.Fatalf("label = %q, want %q", level.label(), label)
		}
	}
}

func TestRhythmSessionsUseOnlySelectedDifficulty(t *testing.T) {
	for _, level := range rhythmDifficulties {
		t.Run(level.name, func(t *testing.T) {
			g := newGame()
			g.tab = rhythmsTab
			defer g.showDifficultySelection()
			prefix := level.name + string(filepath.Separator)
			if err := g.startSession(level); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 30; i++ {
				previous := g.current.name
				if err := g.sampleImage(level); err != nil {
					t.Fatal(err)
				}
				if !strings.HasPrefix(g.current.name, prefix) || g.current.name == previous {
					t.Fatalf("endless rhythm %q repeated or outside %s", g.current.name, level.name)
				}
			}

			g.showDifficultySelection()
			g.endless[rhythmsTab] = false
			if err := g.startSession(level); err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]bool)
			for !g.completed {
				if seen[g.current.name] || !strings.HasPrefix(g.current.name, prefix) {
					t.Fatalf("finite rhythm %q repeated or outside %s", g.current.name, level.name)
				}
				seen[g.current.name] = true
				if err := g.sampleImage(level); err != nil {
					t.Fatal(err)
				}
			}
			paths, _ := rhythmPaths(imageAssets, rhythmRoot, level)
			if len(seen) != len(paths) || g.difficulty.kind() != "rhythm" {
				t.Fatalf("saw %d rhythms, want %d", len(seen), len(paths))
			}
		})
	}
}

func TestTabsKeepSeparateEndlessModeAndBackReturnsToOrigin(t *testing.T) {
	g := newGame()
	g.tab = rhythmsTab
	g.endless[rhythmsTab] = false
	if !g.endless[notesTab] {
		t.Fatal("toggling rhythms changed the notes Endless Mode")
	}
	if len(g.levels()) != len(rhythmDifficulties) {
		t.Fatal("rhythms tab should list rhythm difficulties")
	}
	if err := g.startSession(rhythmDifficulties[0]); err != nil {
		t.Fatal(err)
	}
	g.tab = notesTab
	g.showDifficultySelection()
	if g.tab != rhythmsTab {
		t.Fatal("Back should return to the tab the session started from")
	}
	if g.endless[rhythmsTab] || !g.endless[notesTab] {
		t.Fatal("Back changed the per-tab Endless Mode settings")
	}
}
