package products

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

var (
	title string
)

const addProductUrl = ProductURL + "/add"

func addProduct(params map[string]any) (map[string]any, error) {
	body, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("error marshalling product params: %w", err)
		}

		req, err := http.NewRequest(http.MethodPost, addProductUrl, bytes.NewBuffer(body))
		if err != nil {
			return nil, fmt.Errorf("error creating add product request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")

		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("error adding product request: %w", err)
		}

		if r.StatusCode != http.StatusCreated {
			return nil, errors.New("adding product unsuccessful")
		}

		response := map[string]any{}

		if err := json.NewDecoder(r.Body).Decode(&response); err != nil {
			return nil, fmt.Errorf("errro")
		}
		return response, nil
		
}


var createProductCmd = &cobra.Command{
	Use: "create",
	RunE: func(cmd *cobra.Command, args []string) error {
		params := map[string]any{
			"title": title,
		}


		// add product
		response, err := addProduct(params)

		if err != nil {
			return fmt.Errorf("error adding product: %w", err)
		}

		// output format
		fmtResponse, err := json.MarshalIndent(response, "", "	")
		if err != nil {
			return fmt.Errorf("error formatting: %w", err)
		}

		fmt.Println(string(fmtResponse))
		return nil
	},
}

func init() {
	createProductCmd.Flags().StringVarP(&title, "title", "t", "", "title for the product")
	ProductsCmd.AddCommand(createProductCmd)
}

