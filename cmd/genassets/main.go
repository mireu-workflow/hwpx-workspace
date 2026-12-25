package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "deploy/assets", "Output directory for marketplace PNG assets")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	sizes := []int{32, 48, 96, 128}
	for _, s := range sizes {
		img := drawIcon(s)
		path := filepath.Join(*outDir, fmt.Sprintf("icon-%d.png", s))
		if err := savePNG(path, img); err != nil {
			fmt.Fprintf(os.Stderr, "save %s: %v\n", path, err)
			os.Exit(1)
		}
		fmt.Printf("generated %s (%dx%d)\n", path, s, s)
	}

	// Update logo.png (128x128) to match icon-128.png
	if err := savePNG(filepath.Join(*outDir, "logo.png"), drawIcon(128)); err != nil {
		fmt.Fprintf(os.Stderr, "save logo.png: %v\n", err)
		os.Exit(1)
	}

	banner := drawBanner(220, 140)
	bannerPath := filepath.Join(*outDir, "banner-220x140.png")
	if err := savePNG(bannerPath, banner); err != nil {
		fmt.Fprintf(os.Stderr, "save %s: %v\n", bannerPath, err)
		os.Exit(1)
	}
	fmt.Printf("generated %s (220x140)\n", bannerPath)

	screenshot := drawScreenshot(1280, 800)
	ssPath := filepath.Join(*outDir, "screenshot-1280x800.png")
	if err := savePNG(ssPath, screenshot); err != nil {
		fmt.Fprintf(os.Stderr, "save %s: %v\n", ssPath, err)
		os.Exit(1)
	}
	fmt.Printf("generated %s (1280x800)\n", ssPath)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	draw.Draw(img, image.Rect(x0, y0, x1, y1), &image.Uniform{c}, image.Point{}, draw.Src)
}

func drawRoundedBg(img *image.RGBA, bg color.RGBA, radius int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			in := true
			if x < radius && y < radius {
				dx, dy := radius-x, radius-y
				in = dx*dx+dy*dy <= radius*radius
			} else if x >= w-radius && y < radius {
				dx, dy := x-(w-radius-1), radius-y
				in = dx*dx+dy*dy <= radius*radius
			} else if x < radius && y >= h-radius {
				dx, dy := radius-x, y-(h-radius-1)
				in = dx*dx+dy*dy <= radius*radius
			} else if x >= w-radius && y >= h-radius {
				dx, dy := x-(w-radius-1), y-(h-radius-1)
				in = dx*dx+dy*dy <= radius*radius
			}
			if in {
				img.SetRGBA(x, y, bg)
			}
		}
	}
}

// drawIcon renders a crisp Google-blue document + bridge icon at any square size.
func drawIcon(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	primary := color.RGBA{R: 26, G: 115, B: 232, A: 255} // Google Blue #1A73E8
	accent := color.RGBA{R: 15, G: 157, B: 88, A: 255}   // Bridge Green #0F9D58
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	softBlue := color.RGBA{R: 210, G: 227, B: 252, A: 255}

	drawRoundedBg(img, primary, size/5)

	// Document card
	padX := size * 22 / 100
	padY := size * 16 / 100
	fillRect(img, padX, padY, size-padX, size-padY, white)

	// Document lines
	lineX0 := size * 30 / 100
	lineX1 := size * 70 / 100
	lineH := max(2, size*7/100)
	fillRect(img, lineX0, size*28/100, lineX1, size*28/100+lineH, primary)
	fillRect(img, lineX0, size*42/100, size*62/100, size*42/100+lineH, softBlue)
	fillRect(img, lineX0, size*56/100, lineX1, size*56/100+lineH, softBlue)

	// Bottom green bridge bar
	fillRect(img, lineX0, size*70/100, lineX1, size*70/100+max(3, size*9/100), accent)
	return img
}

// drawBanner renders a 220x140 Marketplace card banner.
func drawBanner(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{R: 18, G: 43, B: 84, A: 255}
	accent := color.RGBA{R: 26, G: 115, B: 232, A: 255}
	green := color.RGBA{R: 15, G: 157, B: 88, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	muted := color.RGBA{R: 168, G: 199, B: 250, A: 255}

	fillRect(img, 0, 0, w, h, bg)
	fillRect(img, 0, h-10, w, h, accent)
	fillRect(img, w/2, h-10, w, h, green)

	// Left: icon
	icon := drawIcon(72)
	draw.Draw(img, image.Rect(24, 30, 96, 102), icon, image.Point{}, draw.Over)

	// Right: stylized bars representing HWPX <-> Docs
	fillRect(img, 114, 38, 196, 52, white)
	fillRect(img, 114, 62, 182, 72, muted)
	fillRect(img, 114, 82, 168, 92, green)
	return img
}

// drawScreenshot renders a clean 1280x800 Google Docs + HWPX Bridge side-panel preview.
func drawScreenshot(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	canvasBg := color.RGBA{R: 248, G: 249, B: 250, A: 255}
	topBar := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	border := color.RGBA{R: 218, G: 220, B: 224, A: 255}
	primary := color.RGBA{R: 26, G: 115, B: 232, A: 255}
	green := color.RGBA{R: 15, G: 157, B: 88, A: 255}
	textDark := color.RGBA{R: 60, G: 64, B: 67, A: 255}
	textLight := color.RGBA{R: 189, G: 193, B: 198, A: 255}

	fillRect(img, 0, 0, w, h, canvasBg)

	// Top Docs header bar
	fillRect(img, 0, 0, w, 72, topBar)
	fillRect(img, 0, 72, w, 74, border)
	fillRect(img, 24, 18, 60, 54, primary)
	fillRect(img, 76, 26, 320, 42, textDark)

	// Center Google Doc page
	fillRect(img, 110, 110, 810, 760, topBar)
	fillRect(img, 110, 110, 810, 112, border)
	fillRect(img, 170, 170, 540, 196, textDark)
	for i := 0; i < 10; i++ {
		y := 230 + i*44
		endX := 740
		if i%3 == 2 {
			endX = 620
		}
		fillRect(img, 170, y, endX, y+16, textLight)
	}

	// Right Add-on Side Panel (HWPX Bridge)
	panelX := 920
	fillRect(img, panelX, 74, w, h, topBar)
	fillRect(img, panelX, 74, panelX+2, h, border)

	// Panel header
	icon := drawIcon(48)
	draw.Draw(img, image.Rect(panelX+24, 98, panelX+72, 146), icon, image.Point{}, draw.Over)
	fillRect(img, panelX+88, 112, panelX+280, 132, textDark)
	fillRect(img, panelX+24, 166, w-24, 168, border)

	// Export to HWPX button card
	fillRect(img, panelX+24, 196, w-24, 296, color.RGBA{R: 232, G: 240, B: 254, A: 255})
	fillRect(img, panelX+44, 224, w-44, 268, primary)

	// Import from HWPX button card
	fillRect(img, panelX+24, 324, w-24, 424, color.RGBA{R: 230, G: 244, B: 234, A: 255})
	fillRect(img, panelX+44, 352, w-44, 396, green)

	// Status info lines
	fillRect(img, panelX+24, 464, panelX+240, 480, textDark)
	fillRect(img, panelX+24, 500, w-48, 514, textLight)
	fillRect(img, panelX+24, 528, w-72, 542, textLight)

	return img
}
