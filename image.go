package gaxis

// Image represents a transmitted image in the terminal's memory.
type Image struct {
	ID     uint32
	Width  int
	Height int
}

// ImagePlacement positions an image in a cell.
type ImagePlacement struct {
	ImageID uint32
	Options DrawImageOpts
}

// DrawImageOpts controls how an image is displayed.
type DrawImageOpts struct {
	PixelOffset *[2]int // {x, y} sub-cell pixel offset
	ZIndex      int
	Clip        *ImageClip
	Scale       ImageScale
	Size        *[2]int // {cols, rows}
}

// ImageClip specifies a clip region of the source image.
type ImageClip struct {
	X, Y, Width, Height int
}

// ImageScale controls image scaling behavior.
type ImageScale int

// Image scaling modes.
const (
	ScaleNone ImageScale = iota
	ScaleFill
	ScaleFit
	ScaleContain
)

// CellSize returns the image size in terminal cells.
func (img Image) CellSize(w Window) (cols, rows int) {
	if w.scr.widthPix == 0 || w.scr.heightPix == 0 ||
		w.scr.width == 0 || w.scr.height == 0 {
		return 0, 0
	}
	pixPerCol := (w.scr.widthPix + w.scr.width - 1) / w.scr.width
	pixPerRow := (w.scr.heightPix + w.scr.height - 1) / w.scr.height
	if pixPerCol == 0 || pixPerRow == 0 {
		return 0, 0
	}
	cols = (img.Width + pixPerCol - 1) / pixPerCol
	rows = (img.Height + pixPerRow - 1) / pixPerRow
	return
}

// Draw places the image in the window at (0,0).
func (img Image) Draw(w Window, opts DrawImageOpts) {
	p := ImagePlacement{ImageID: img.ID, Options: opts}
	w.SetCell(0, 0, Cell{Grapheme: " ", Width: 1, Image: &p})
}
