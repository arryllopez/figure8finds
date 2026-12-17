package sail

import (
	"math/big"
)

type PriceSummary struct {
	VariantID     string
	VariantTitle  string
	ProductPrice  *big.Rat
	OriginalPrice *big.Rat
	SalePrice     *big.Rat
	Savings       *big.Rat
}

type AvailabilitySpecs struct {
	StoreSpecificAvailability map[string]string
	PickupAvailability        map[string]string
	StoreOrder                []string
	OnlineDelivery            bool
}

type Product struct {
	Name         string
	Prices       PriceSummary
	URL          string
	Availability AvailabilitySpecs
}

func FormatPrice(price *big.Rat) string {
	if price == nil {
		return "Unavailable"
	}
	return "$" + price.FloatString(2)
}

func FormatProduct(product Product) string {
	prices := product.Prices
	onSale := prices.OriginalPrice != nil && prices.SalePrice != nil

	output := "Product Name: " + product.Name + "\n" +
		"Variant: " + prices.VariantTitle + "\n"
	if onSale {
		output += "Original Price: " + FormatPrice(prices.OriginalPrice) + "\n" +
			"Sale Price: " + FormatPrice(prices.SalePrice) + "\n" +
			"Savings: " + FormatPrice(prices.Savings) + "\n"
	} else {
		status := "Not on sale"
		if prices.ProductPrice == nil {
			status = "Price unavailable"
		}
		output += "Price: " + FormatPrice(prices.ProductPrice) + "\n" +
			"Status: " + status + "\n"
	}

	delivery := "Unavailable"
	if product.Availability.OnlineDelivery {
		delivery = "Available"
	}
	output += "Online delivery: " + delivery + "\n" +
		"Pickup availability by store:\n"
	for _, store := range product.Availability.StoreOrder {
		output += "  " + store + ": " + product.Availability.PickupAvailability[store] + "\n"
	}
	output += "In-store availability by store:\n"
	for _, store := range product.Availability.StoreOrder {
		output += "  " + store + ": " + product.Availability.StoreSpecificAvailability[store] + "\n"
	}
	return output + "Product URL: " + product.URL + "\n---------------------------"
}
