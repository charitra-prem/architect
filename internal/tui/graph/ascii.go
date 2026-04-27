package graph

import (
	"math"
	"strings"
)

// ASCIICanvas represents a canvas for drawing ASCII art
type ASCIICanvas struct {
	Width   int
	Height  int
	Pixels  [][]rune
	Colors  [][]string // ANSI color codes for each cell
}

// NewASCIICanvas creates a new ASCII canvas
func NewASCIICanvas(width, height int) *ASCIICanvas {
	pixels := make([][]rune, height)
	colors := make([][]string, height)
	for i := range pixels {
		pixels[i] = make([]rune, width)
		colors[i] = make([]string, width)
		for j := range pixels[i] {
			pixels[i][j] = ' '
			colors[i][j] = ""
		}
	}
	return &ASCIICanvas{
		Width:  width,
		Height: height,
		Pixels: pixels,
		Colors: colors,
	}
}

// BoxChars contains box drawing characters
var BoxChars = struct {
	Horizontal  rune
	Vertical    rune
	TopLeft     rune
	TopRight    rune
	BottomLeft  rune
	BottomRight rune
	Cross       rune
	TDown       rune
	TUp         rune
	TLeft       rune
	TRight      rune
}{
	Horizontal:  '─',
	Vertical:    '│',
	TopLeft:     '┌',
	TopRight:    '┐',
	BottomLeft:  '└',
	BottomRight: '┘',
	Cross:       '┼',
	TDown:       '┬',
	TUp:         '┴',
	TLeft:       '┤',
	TRight:      '├',
}

// DrawBox draws a box with the given dimensions and optional color
func (c *ASCIICanvas) DrawBox(x, y, width, height int, color string) {
	if width < 2 || height < 2 {
		return
	}

	// Clamp to canvas bounds
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+width > c.Width {
		width = c.Width - x
	}
	if y+height > c.Height {
		height = c.Height - y
	}

	// Draw corners
	c.setPixel(x, y, BoxChars.TopLeft, color)
	c.setPixel(x+width-1, y, BoxChars.TopRight, color)
	c.setPixel(x, y+height-1, BoxChars.BottomLeft, color)
	c.setPixel(x+width-1, y+height-1, BoxChars.BottomRight, color)

	// Draw horizontal lines
	for i := 1; i < width-1; i++ {
		c.setPixel(x+i, y, BoxChars.Horizontal, color)
		c.setPixel(x+i, y+height-1, BoxChars.Horizontal, color)
	}

	// Draw vertical lines
	for i := 1; i < height-1; i++ {
		c.setPixel(x, y+i, BoxChars.Vertical, color)
		c.setPixel(x+width-1, y+i, BoxChars.Vertical, color)
	}
}

// DrawText draws text inside the canvas
func (c *ASCIICanvas) DrawText(x, y int, text string, color string) {
	for i, ch := range text {
		if x+i >= 0 && x+i < c.Width && y >= 0 && y < c.Height {
			c.Pixels[y][x+i] = ch
			if color != "" {
				c.Colors[y][x+i] = color
			}
		}
	}
}

// DrawLabel draws a label centered in a box
func (c *ASCIICanvas) DrawLabel(x, y, boxWidth int, text string, color string) {
	// Truncate text if needed
	maxLen := boxWidth - 2
	if len(text) > maxLen {
		text = text[:maxLen-1] + "…"
	}

	// Center the text
	textX := x + (boxWidth-len(text))/2
	c.DrawText(textX, y, text, color)
}

// DrawLine draws a line between two points using Bresenham's algorithm
func (c *ASCIICanvas) DrawLine(x1, y1, x2, y2 int, color string) {
	// Use simple line drawing
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)

	var sx, sy int
	if x1 < x2 {
		sx = 1
	} else {
		sx = -1
	}
	if y1 < y2 {
		sy = 1
	} else {
		sy = -1
	}

	err := dx - dy

	for {
		// Draw the character based on line direction
		if x1 >= 0 && x1 < c.Width && y1 >= 0 && y1 < c.Height {
			ch := c.getLineChar(x1, y1, x2, y2)
			c.setPixel(x1, y1, ch, color)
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

// DrawEdge draws an edge between two nodes (boxes)
func (c *ASCIICanvas) DrawEdge(fromX, fromY, toX, toY int, weight int, color string) {
	// Calculate connection points on box edges
	// Simple approach: connect center points and trim to box edges

	// Determine direction
	dx := toX - fromX
	dy := toY - fromY

	// Start and end points (will be on box edges)
	startX, startY := fromX, fromY
	endX, endY := toX, toY

	// Adjust for box size (assume ~8x3 boxes)
	boxW, boxH := 8, 3

	// Trim from start (from box)
	if abs(dx) > abs(dy) {
		// Horizontal-ish connection
		if dx > 0 {
			startX = fromX + boxW/2
		} else {
			startX = fromX - boxW/2
		}
	} else {
		// Vertical-ish connection
		if dy > 0 {
			startY = fromY + boxH/2
		} else {
			startY = fromY - boxH/2
		}
	}

	// Trim from end (to box)
	if abs(dx) > abs(dy) {
		if dx > 0 {
			endX = toX - boxW/2
		} else {
			endX = toX + boxW/2
		}
	} else {
		if dy > 0 {
			endY = toY - boxH/2
		} else {
			endY = toY + boxH/2
		}
	}

	// Draw the line
	c.DrawLine(startX, startY, endX, endY, color)

	// Draw weight indicator for strong connections
	if weight > 1 {
		midX := (startX + endX) / 2
		midY := (startY + endY) / 2
		if midX >= 0 && midX < c.Width && midY >= 0 && midY < c.Height {
			weightChar := '●'
			if weight > 3 {
				weightChar = '◆'
			}
			c.setPixel(midX, midY, weightChar, color)
		}
	}
}

// getLineChar determines the appropriate character for a line segment
func (c *ASCIICanvas) getLineChar(x, y, targetX, targetY int) rune {
	dx := targetX - x
	dy := targetY - y

	// Determine dominant direction
	if abs(dx) > abs(dy)*2 {
		// Mostly horizontal
		return BoxChars.Horizontal
	} else if abs(dy) > abs(dx)*2 {
		// Mostly vertical
		return BoxChars.Vertical
	} else {
		// Diagonal - use appropriate corner character
		if (dx > 0 && dy > 0) || (dx < 0 && dy < 0) {
			return '╲'
		}
		return '╱'
	}
}

// setPixel sets a pixel with the given character and color
func (c *ASCIICanvas) setPixel(x, y int, ch rune, color string) {
	if x < 0 || x >= c.Width || y < 0 || y >= c.Height {
		return
	}

	// Don't overwrite box corners with lines
	existing := c.Pixels[y][x]
	if isBoxCorner(existing) && !isBoxCorner(ch) {
		return
	}

	c.Pixels[y][x] = ch
	if color != "" {
		c.Colors[y][x] = color
	}
}

// isBoxCorner checks if a character is a box corner
func isBoxCorner(ch rune) bool {
	return ch == BoxChars.TopLeft || ch == BoxChars.TopRight ||
		ch == BoxChars.BottomLeft || ch == BoxChars.BottomRight
}

// Render returns the canvas as a string with ANSI colors
func (c *ASCIICanvas) Render() string {
	var sb strings.Builder

	for y := 0; y < c.Height; y++ {
		for x := 0; x < c.Width; x++ {
			ch := c.Pixels[y][x]
			color := c.Colors[y][x]

			if color != "" {
				sb.WriteString(color)
				sb.WriteRune(ch)
				sb.WriteString("\033[0m")
			} else {
				sb.WriteRune(ch)
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// Clear clears the canvas
func (c *ASCIICanvas) Clear() {
	for y := range c.Pixels {
		for x := range c.Pixels[y] {
			c.Pixels[y][x] = ' '
			c.Colors[y][x] = ""
		}
	}
}

// DrawNode draws a complete node (box + label)
func (c *ASCIICanvas) DrawNode(x, y int, label string, selected, changed bool, color string) {
	boxWidth := len(label) + 4
	if boxWidth < 10 {
		boxWidth = 10
	}
	boxHeight := 3

	// Calculate top-left corner
	topLeftX := x - boxWidth/2
	topLeftY := y - boxHeight/2

	// Draw box with appropriate style
	boxColor := color
	if selected {
		boxColor = "\033[7m" // Reverse video for selection
	}

	c.DrawBox(topLeftX, topLeftY, boxWidth, boxHeight, boxColor)

	// Draw label
	labelColor := color
	if selected {
		labelColor = "\033[7m"
	}
	c.DrawLabel(topLeftX, y, boxWidth, label, labelColor)
}

// Helper functions
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Color codes for terminal output
var (
	ColorReset   = "\033[0m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"
	ColorGray    = "\033[90m"
	ColorBold    = "\033[1m"
	ColorReverse = "\033[7m"
)

// GetDomainColor returns a color for a domain (consistent coloring)
func GetDomainColor(domain string) string {
	colors := []string{
		ColorCyan,
		ColorGreen,
		ColorYellow,
		ColorMagenta,
		ColorBlue,
		ColorRed,
	}

	// Simple hash for consistent coloring
	hash := 0
	for _, ch := range domain {
		hash = (hash*31 + int(ch)) % len(colors)
	}

	return colors[hash]
}

// ScaleAndClamp scales a value from graph coordinates to canvas coordinates
func ScaleAndClamp(value, min, max, targetMin, targetMax float64) int {
	if max == min {
		return int((targetMin + targetMax) / 2)
	}

	scaled := targetMin + (value-min)/(max-min)*(targetMax-targetMin)

	// Clamp
	if scaled < targetMin {
		scaled = targetMin
	}
	if scaled > targetMax {
		scaled = targetMax
	}

	return int(math.Round(scaled))
}
