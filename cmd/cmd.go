package cmd

import (
	"github.com/huiweihuang/go-scaffold-hw/conf"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{Use: "application"}
)

func init() {
	conf.ParseFlag(rootCmd)
}

func Register(cmd *cobra.Command) {
	rootCmd.AddCommand(cmd)
}

func Execute() error {
	return rootCmd.Execute()
}
