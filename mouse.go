package gaxis

// Mouse represents a mouse event.
type Mouse struct {
	Col     int
	Row     int
	XOffset int // sub-cell pixel offset (pixel mouse mode)
	YOffset int
	Button  MouseButton
	Mod     Mod
	Action  MouseAction
}

// MouseButton identifies which mouse button was used.
type MouseButton uint8

// Mouse buttons.
const (
	ButtonLeft MouseButton = iota
	ButtonMiddle
	ButtonRight
	ButtonNone
	ButtonWheelUp    MouseButton = 64
	ButtonWheelDown  MouseButton = 65
	ButtonWheelRight MouseButton = 66
	ButtonWheelLeft  MouseButton = 67
	Button8          MouseButton = 128
	Button9          MouseButton = 129
	Button10         MouseButton = 130
	Button11         MouseButton = 131
)

// MouseAction describes the type of mouse event.
type MouseAction uint8

// Mouse actions.
const (
	MousePress MouseAction = iota
	MouseRelease
	MouseMotion
	MouseDrag
)

// MouseShape is the cursor shape hint sent to the terminal.
type MouseShape uint8

// Mouse cursor shapes.
const (
	ShapeDefault MouseShape = iota
	ShapeText
	ShapePointer
	ShapeHelp
	ShapeProgress
	ShapeWait
	ShapeEWResize
	ShapeNSResize
	ShapeCell
)

var mouseShapeNames = [...]string{
	"default", "text", "pointer", "help",
	"progress", "wait", "ew-resize", "ns-resize", "cell",
}

func (s MouseShape) String() string {
	if int(s) < len(mouseShapeNames) {
		return mouseShapeNames[s]
	}
	return "default"
}
