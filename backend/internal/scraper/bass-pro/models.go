package basspro

import "math/big"

type Product struct {
	Name     string
	Price    *big.Rat
	URL      string
	ImageURL string
}

func FormatPrice(price *big.Rat) string {
	if price == nil {
		return "Unavailable"
	}
	return "$" + price.FloatString(2)
}

func FormatProduct(product Product) string {
	output := "Product Name: " + product.Name + "\n" +
		"Price: " + FormatPrice(product.Price) + "\n" +
		"Product URL: " + product.URL
	if product.ImageURL != "" {
		output += "\nProduct Image: " + product.ImageURL
	}
	return output + "\n---------------------------"
}
