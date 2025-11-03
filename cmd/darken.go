package cmd

import (
	"fmt"
	"os"
	"strconv"

	"colormist/pkg/color"

	"github.com/spf13/cobra"
)

var darkenCmd = &cobra.Command{
	Use:   "darken <color> <amount>",
	Short: "Darken a color by specified amount",
	Long:  `Darken a color by the specified amount (0.0 to 1.0).`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		c, err := color.ParseColor(args[0])
		if err != nil {
			fmt.Printf("Error parsing color: %v\n", err)
			os.Exit(1)
		}

		amount, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			fmt.Printf("Error parsing amount: %v\n", err)
			os.Exit(1)
		}

		result := color.DarkenColor(c, amount)
		fmt.Printf("Darkened color: %s\n", result)
		fmt.Printf("RGB: rgb(%d, %d, %d)\n", result.R, result.G, result.B)
	},
}

func init() {
	rootCmd.AddCommand(darkenCmd)
}
