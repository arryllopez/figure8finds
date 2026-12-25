package main

import (
	"context"
	"fmt"
	"log"

	basspro "github.com/arryllopez/figure8finds/backend/internal/scraper/bass-pro"
	"github.com/arryllopez/figure8finds/backend/internal/scraper/sail"
)

func main() {
	// Sail Scraper
	sailProducts, err := sail.New().Scrape(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, product := range sailProducts {
		fmt.Println(sail.FormatProduct(product))
	}

	// Bass Pro Scraper
	bassProProducts, err := basspro.New().Scrape(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, product := range bassProProducts {
		fmt.Println(basspro.FormatProduct(product))
	}
}
