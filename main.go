package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "colormist",
	Short: "A CLI tool for color manipulation",
	Long:  `Colormist allows you to blend, darken, and lighten colors easily from the command line.`,
}

var blendCmd = &cobra.Command{
	Use:   "blend <color1> <color2> <alpha>",
	Short: "Blend two colors with specified alpha",
	Long:  `Blend two colors together using the specified alpha value (0.0 to 1.0).`,
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		color1, err := ParseColor(args[0])
		if err != nil {
			fmt.Printf("Error parsing first color: %v\n", err)
			os.Exit(1)
		}

		color2, err := ParseColor(args[1])
		if err != nil {
			fmt.Printf("Error parsing second color: %v\n", err)
			os.Exit(1)
		}

		alpha, err := strconv.ParseFloat(args[2], 64)
		if err != nil {
			fmt.Printf("Error parsing alpha value: %v\n", err)
			os.Exit(1)
		}

		result := BlendColors(color1, color2, alpha)
		fmt.Printf("Blended color: %s\n", result)
		fmt.Printf("RGB: rgb(%d, %d, %d)\n", result.R, result.G, result.B)
	},
}

var darkenCmd = &cobra.Command{
	Use:   "darken <color> <amount>",
	Short: "Darken a color by specified amount",
	Long:  `Darken a color by the specified amount (0.0 to 1.0).`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		color, err := ParseColor(args[0])
		if err != nil {
			fmt.Printf("Error parsing color: %v\n", err)
			os.Exit(1)
		}

		amount, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			fmt.Printf("Error parsing amount: %v\n", err)
			os.Exit(1)
		}

		result := DarkenColor(color, amount)
		fmt.Printf("Darkened color: %s\n", result)
		fmt.Printf("RGB: rgb(%d, %d, %d)\n", result.R, result.G, result.B)
	},
}

var lightenCmd = &cobra.Command{
	Use:   "lighten <color> <amount>",
	Short: "Lighten a color by specified amount",
	Long:  `Lighten a color by the specified amount (0.0 to 1.0).`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		color, err := ParseColor(args[0])
		if err != nil {
			fmt.Printf("Error parsing color: %v\n", err)
			os.Exit(1)
		}

		amount, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			fmt.Printf("Error parsing amount: %v\n", err)
			os.Exit(1)
		}

		result := LightenColor(color, amount)
		fmt.Printf("Lightened color: %s\n", result)
		fmt.Printf("RGB: rgb(%d, %d, %d)\n", result.R, result.G, result.B)
	},
}

func init() {
	rootCmd.AddCommand(blendCmd)
	rootCmd.AddCommand(darkenCmd)
	rootCmd.AddCommand(lightenCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
