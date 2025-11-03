package cmd

import (
	"fmt"
	"os"
	"strconv"

	"colormist/pkg/color"

	"github.com/spf13/cobra"
)

var blendCmd = &cobra.Command{
	Use:   "blend <color1> <color2> <alpha>",
	Short: "Blend two colors with specified alpha",
	Long:  `Blend two colors together using the specified alpha value (0.0 to 1.0).`,
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		color1, err := color.ParseColor(args[0])
		if err != nil {
			fmt.Printf("Error parsing first color: %v\n", err)
			os.Exit(1)
		}

		color2, err := color.ParseColor(args[1])
		if err != nil {
			fmt.Printf("Error parsing second color: %v\n", err)
			os.Exit(1)
		}

		alpha, err := strconv.ParseFloat(args[2], 64)
		if err != nil {
			fmt.Printf("Error parsing alpha value: %v\n", err)
			os.Exit(1)
		}

		result := color.BlendColors(color1, color2, alpha)
		fmt.Printf("Blended color: %s\n", result)
		fmt.Printf("RGB: rgb(%d, %d, %d)\n", result.R, result.G, result.B)
	},
}

func init() {
	rootCmd.AddCommand(blendCmd)
}
