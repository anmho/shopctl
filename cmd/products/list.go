package products

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/spf13/cobra"
)



var listProductsCmd = &cobra.Command{
	Use:                    "list",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := http.Get(ProductURL)
		if err != nil {
			return fmt.Errorf("error calling list product endpoint %w", err)
		}

		if r.StatusCode == http.StatusOK {
			var response map[string]any

			if err := json.NewDecoder(r.Body).Decode(&response); err != nil {
				return fmt.Errorf("error deserializing list products response: %w", err)
			}

			products, ok  := response["products"]
			if ok {
				fmtProducts, err := json.MarshalIndent(products, "", "	")
				if err != nil {
					return fmt.Errorf("failed to format products json: %w", err)
				}
				fmt.Println(string(fmtProducts))
			} else {
				log.Printf("failed to list products: code %d", r.StatusCode)
			}
		}
		return nil
	},
}


func init() {
	ProductsCmd.AddCommand(listProductsCmd)
}