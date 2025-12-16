package main

import (
	"fmt"
	"log"
	"os"

	"github.com/anmho/shopctl/cmd"
	"github.com/spf13/viper"
)

type Config struct {
	Products struct {
		APIURL string `mapstructure:"api.url"`

	} `mapstructure:"products"`

}

func main() {
	viper.SetConfigType("yaml")
	viper.SetConfigFile("config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("reading config: %s\n", err)
	}


	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error executing shopctl")
	}
}