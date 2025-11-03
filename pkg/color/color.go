package color

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Color struct {
	R, G, B uint8
}

func (c Color) String() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func (c Color) RGB() (uint8, uint8, uint8) {
	return c.R, c.G, c.B
}

func ParseColor(input string) (Color, error) {
	input = strings.TrimSpace(input)

	if strings.HasPrefix(input, "#") {
		return parseHex(input[1:])
	}

	if strings.HasPrefix(input, "rgb(") && strings.HasSuffix(input, ")") {
		return parseRGB(input[4 : len(input)-1])
	}

	return parseHex(input)
}

func parseHex(hex string) (Color, error) {
	if len(hex) == 3 {
		hex = string(hex[0]) + string(hex[0]) + string(hex[1]) + string(hex[1]) + string(hex[2]) + string(hex[2])
	}

	if len(hex) != 6 {
		return Color{}, fmt.Errorf("invalid hex color format")
	}

	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return Color{}, fmt.Errorf("invalid red component: %v", err)
	}

	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return Color{}, fmt.Errorf("invalid green component: %v", err)
	}

	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return Color{}, fmt.Errorf("invalid blue component: %v", err)
	}

	return Color{R: uint8(r), G: uint8(g), B: uint8(b)}, nil
}

func parseRGB(rgb string) (Color, error) {
	parts := strings.Split(rgb, ",")
	if len(parts) != 3 {
		return Color{}, fmt.Errorf("invalid RGB format, expected 3 components")
	}

	r, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || r < 0 || r > 255 {
		return Color{}, fmt.Errorf("invalid red component")
	}

	g, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || g < 0 || g > 255 {
		return Color{}, fmt.Errorf("invalid green component")
	}

	b, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil || b < 0 || b > 255 {
		return Color{}, fmt.Errorf("invalid blue component")
	}

	return Color{R: uint8(r), G: uint8(g), B: uint8(b)}, nil
}

func BlendColors(color1, color2 Color, alpha float64) Color {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}

	invAlpha := 1.0 - alpha

	r := uint8(float64(color1.R)*invAlpha + float64(color2.R)*alpha)
	g := uint8(float64(color1.G)*invAlpha + float64(color2.G)*alpha)
	b := uint8(float64(color1.B)*invAlpha + float64(color2.B)*alpha)

	return Color{R: r, G: g, B: b}
}

func DarkenColor(color Color, amount float64) Color {
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}

	factor := 1.0 - amount

	r := uint8(math.Round(float64(color.R) * factor))
	g := uint8(math.Round(float64(color.G) * factor))
	b := uint8(math.Round(float64(color.B) * factor))

	return Color{R: r, G: g, B: b}
}

func LightenColor(color Color, amount float64) Color {
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}

	r := uint8(math.Round(float64(color.R) + (255.0-float64(color.R))*amount))
	g := uint8(math.Round(float64(color.G) + (255.0-float64(color.G))*amount))
	b := uint8(math.Round(float64(color.B) + (255.0-float64(color.B))*amount))

	return Color{R: r, G: g, B: b}
}
