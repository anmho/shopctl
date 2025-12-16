package cmd

import (
	"github.com/anmho/shopctl/cmd/products"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
}

func Execute() error {
	rootCmd.AddCommand(products.ProductsCmd)
	return rootCmd.Execute()
}