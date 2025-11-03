# Colormist

A simple Go CLI application for color manipulation. Blend, darken, and lighten colors easily from the command line.

## Installation

```bash
go build -o colormist
```

## Usage

### Blend Colors
Blend two colors with a specified alpha value (0.0 to 1.0):

```bash
./colormist blend "#ff0000" "#0000ff" 0.5
./colormist blend "rgb(255, 0, 0)" "#0000ff" 0.3
```

### Darken Color
Darken a color by a specified amount (0.0 to 1.0):

```bash
./colormist darken "#ff0000" 0.2
./colormist darken "rgb(255, 100, 50)" 0.5
```

### Lighten Color
Lighten a color by a specified amount (0.0 to 1.0):

```bash
./colormist lighten "#800000" 0.3
./colormist lighten "rgb(100, 50, 200)" 0.4
```

## Color Formats

The tool supports the following color input formats:
- Hex: `#ff0000`, `#f00`, `ff0000`, `f00`
- RGB: `rgb(255, 0, 0)`

## Examples

```bash
# Blend red and blue with 50% alpha
./colormist blend "#ff0000" "#0000ff" 0.5
# Output: Blended color: #800080

# Darken red by 30%
./colormist darken "#ff0000" 0.3
# Output: Darkened color: #b30000

# Lighten dark red by 40%
./colormist lighten "#800000" 0.4
# Output: Lightened color: #cc6666
```