package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cidrconv",
	Short: "A CLI tool for converting between CIDR and IP addresses",
	Long:  `cidrconv is a command line tool that allows you to convert between CIDR notation and IP addresses.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
