package products

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)


type UpdateParams struct {
	Title string `json:"title"`
}

var updateParams UpdateParams



var updateCmd = &cobra.Command{
	Use: "update ",

	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		productID := args[0]

		var updateProductUrl = ProductURL + "/" + productID


		body, err := json.Marshal(&updateParams)
		if err != nil {
			return err
		}

		req, err := http.NewRequest(http.MethodPut, updateProductUrl, bytes.NewBuffer(body))
		if err != nil {
			return err
		}

		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}

		switch r.StatusCode {
		case http.StatusOK:
			response := map[string]any{}

			if err := json.NewDecoder(r.Body).Decode(&response); err != nil {
			return err
			}

			fmtResp, err := json.MarshalIndent(response, "", "	")

			if err != nil {
				return err
			}

			fmt.Println(string(fmtResp))
		default:
			
		}

		return nil
	},
}


func init() {
	updateCmd.Flags().StringVarP(&updateParams.Title, "title", "t", "", "title to update product")
	ProductsCmd.AddCommand(updateCmd)
}