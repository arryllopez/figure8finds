package basspro

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strings"

	rendered "github.com/arryllopez/figure8finds/backend/internal/scraper/playwright"
)

const (
	baseURL       = "https://www.basspro.ca"
	fishingRodURL = "/l/fishing-rods#"
	maxNumResults = "numberOfResults=108"

	productItemSelector = `#main [id^="item_"]`
	productCardDataJS   = `() => JSON.stringify(Array.from(document.querySelectorAll("#main [id^='item_']")).map(item => {
		const link = item.querySelector('a[href^="/p/"]');
		const price = item.querySelector('span[title="Pricing"]');
		const image = link?.querySelector("img");
		return {
			name: link?.getAttribute("title")?.trim() || link?.textContent?.trim() || image?.alt?.trim() || "",
			price: price?.querySelector("[aria-label]")?.getAttribute("aria-label") || price?.textContent?.trim() || "",
			url: link?.href || "",
			imageURL: image?.src || ""
		};
	}))`
)

var displayPricePattern = regexp.MustCompile(`\d[\d,]*(?:\.\d{1,2})?`)

type Scraper struct {
	newSession func() (rendered.PageSession, error)
}

func New() *Scraper {
	return &Scraper{newSession: rendered.NewSession}
}

func (s *Scraper) Scrape(ctx context.Context) (products []Product, err error) {
	session, err := s.newSession()
	if err != nil {
		return nil, fmt.Errorf("start Bass Pro Playwright session: %w", err)
	}
	defer func() {
		if closeErr := session.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close Bass Pro Playwright session: %w", closeErr))
		}
	}()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	collectionURL := baseURL + fishingRodURL + maxNumResults
	if err := session.NavigateAndWait(collectionURL, productItemSelector); err != nil {
		return nil, fmt.Errorf("load Bass Pro fishing rods from %s: %w", collectionURL, err)
	}
	renderedProducts, err := session.Evaluate(productCardDataJS)
	if err != nil {
		return nil, fmt.Errorf("read Bass Pro product cards: %w", err)
	}
	products, err = parseProducts(renderedProducts)
	if err != nil {
		return nil, fmt.Errorf("parse Bass Pro product cards: %w", err)
	}
	return products, nil
}

type renderedProduct struct {
	Name     string `json:"name"`
	Price    string `json:"price"`
	URL      string `json:"url"`
	ImageURL string `json:"imageURL"`
}

func parseProducts(value any) ([]Product, error) {
	encoded, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("Playwright returned %T for Bass Pro products, want JSON string", value)
	}
	var renderedProducts []renderedProduct
	if err := json.Unmarshal([]byte(encoded), &renderedProducts); err != nil {
		return nil, fmt.Errorf("decode Bass Pro products: %w", err)
	}

	products := make([]Product, 0, len(renderedProducts))
	for index, renderedProduct := range renderedProducts {
		name := strings.TrimSpace(renderedProduct.Name)
		if name == "" {
			return nil, fmt.Errorf("Bass Pro product %d has no name", index+1)
		}
		price, err := parsePrice(renderedProduct.Price, name)
		if err != nil {
			return nil, fmt.Errorf("Bass Pro product %d: %w", index+1, err)
		}
		productURL, err := resolveProductURL(renderedProduct.URL)
		if err != nil {
			return nil, fmt.Errorf("Bass Pro product %q: %w", name, err)
		}
		imageURL := strings.TrimSpace(renderedProduct.ImageURL)
		products = append(products, Product{
			Name:     name,
			Price:    price,
			URL:      productURL,
			ImageURL: imageURL,
		})
	}
	return products, nil
}

func parsePrice(value, productName string) (*big.Rat, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(value), ",", "")
	priceText := displayPricePattern.FindString(normalized)
	if priceText == "" {
		return nil, fmt.Errorf("invalid displayed price %q", value)
	}
	price, ok := new(big.Rat).SetString(priceText)
	if !ok || price.Sign() <= 0 {
		return nil, fmt.Errorf("invalid displayed price %q for %s", value, productName)
	}
	return price, nil
}

func resolveProductURL(href string) (string, error) {
	if strings.TrimSpace(href) == "" {
		return "", fmt.Errorf("missing product link")
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse Bass Pro base URL: %w", err)
	}
	reference, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return "", fmt.Errorf("parse product URL %q: %w", href, err)
	}
	resolved := base.ResolveReference(reference)
	if resolved.Host != base.Host || (resolved.Scheme != "https" && resolved.Scheme != "http") {
		return "", fmt.Errorf("unexpected product URL %q", resolved.String())
	}
	return resolved.String(), nil
}
