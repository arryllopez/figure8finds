package main

import (
	"context"
	"fmt"
	"log"

	"github.com/arryllopez/figure8finds/backend/internal/scraper/sail"
)

func main() {
	products, err := sail.New(nil).Scrape(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, product := range products {
		fmt.Println(sail.FormatProduct(product))
	}
}
