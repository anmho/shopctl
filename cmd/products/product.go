package products

import "github.com/spf13/cobra"

const (
	ProductURL = "https://dummyjson.com/products"
)

var ProductsCmd = &cobra.Command{
	Use: "products",
	Short: "Manage products inventory",
}
