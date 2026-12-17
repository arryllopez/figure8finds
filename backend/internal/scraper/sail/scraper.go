package sail

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

const (
	apiPageSize        = 25
	maxCategoryPages   = 10
	requestTimeout     = 60 * time.Second
	minRequestInterval = 2 * time.Second
	userAgent          = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/15.1 Safari/605.1.15"
)

type Category string

const (
	FishingRods        Category = "fishing-rods"
	FishingReels       Category = "fishing-reels"
	FishingLures       Category = "fishing-lures"
	FishingAccessories Category = "fishing-accessories"
	Clothing           Category = "clothing"
)

var categories = []Category{
	FishingRods,
	FishingReels,
	FishingLures,
	FishingAccessories,
	Clothing,
}

type Scraper struct {
	client      *http.Client
	baseURL     string
	baseSiteURL string
	minInterval time.Duration
	lastStarted time.Time
	requestMu   sync.Mutex
}

func New(client *http.Client) *Scraper {
	if client == nil {
		client = &http.Client{Timeout: requestTimeout}
	}
	return newScraper(client, minRequestInterval)
}

func newScraper(client *http.Client, interval time.Duration) *Scraper {
	return &Scraper{
		client:      client,
		baseURL:     "https://www.sail.ca/en-ca/collections/",
		baseSiteURL: "https://www.sail.ca",
		minInterval: interval,
	}
}

func (s *Scraper) Scrape(ctx context.Context) ([]Product, error) {
	return s.ScrapeCategory(ctx, string(FishingRods))
}

func (s *Scraper) ScrapeCategory(ctx context.Context, category string) ([]Product, error) {
	if !isSupportedCategory(Category(category)) {
		return nil, fmt.Errorf("unsupported SAIL category %q", category)
	}
	collectionURL := s.baseURL + category
	var products []Product
	for page := 1; page <= maxCategoryPages; page++ {
		productsURL := collectionURL + "/products.json?limit=" +
			strconv.Itoa(apiPageSize) + "&page=" + strconv.Itoa(page)
		items, err := s.fetchProducts(ctx, productsURL)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			break
		}
		for _, item := range items {
			scraped, err := s.scrapeProduct(ctx, item)
			if err != nil {
				return nil, err
			}
			products = append(products, scraped...)
		}
	}
	return products, nil
}

func isSupportedCategory(category Category) bool {
	for _, supported := range categories {
		if category == supported {
			return true
		}
	}
	return false
}

type productsResponse struct {
	Products json.RawMessage `json:"products"`
}

type rawProduct struct {
	Title    json.RawMessage `json:"title"`
	Handle   json.RawMessage `json:"handle"`
	Variants []rawVariant    `json:"variants"`
}

type rawVariant struct {
	ID             json.RawMessage `json:"id"`
	Title          json.RawMessage `json:"title"`
	Price          json.RawMessage `json:"price"`
	CompareAtPrice json.RawMessage `json:"compare_at_price"`
}

func (s *Scraper) fetchProducts(ctx context.Context, requestURL string) ([]rawProduct, error) {
	body, err := s.fetch(ctx, requestURL)
	if err != nil {
		return nil, fmt.Errorf("fetch SAIL products from %s: %w", requestURL, err)
	}
	var response productsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("parse SAIL product response from %s: %w", requestURL, err)
	}
	trimmed := strings.TrimSpace(string(response.Products))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("SAIL product response did not contain a products array: %s", requestURL)
	}
	var products []rawProduct
	if err := json.Unmarshal(response.Products, &products); err != nil {
		return nil, fmt.Errorf("parse SAIL products from %s: %w", requestURL, err)
	}
	return products, nil
}

func (s *Scraper) scrapeProduct(ctx context.Context, product rawProduct) ([]Product, error) {
	name, err := requiredText(product.Title, "title")
	if err != nil {
		return nil, fmt.Errorf("SAIL product: %w", err)
	}
	handle, err := requiredText(product.Handle, "handle")
	if err != nil {
		return nil, fmt.Errorf("SAIL product %q: %w", name, err)
	}
	if len(product.Variants) == 0 {
		return nil, fmt.Errorf("SAIL product has no variants: %s", name)
	}

	productURL := s.baseSiteURL + "/en-ca/products/" + url.PathEscape(handle)
	results := make([]Product, 0, len(product.Variants))
	for _, variant := range product.Variants {
		prices, err := summarizePrice(variant, name)
		if err != nil {
			return nil, err
		}
		variantURL := productURL + "?variant=" + url.QueryEscape(prices.VariantID)
		availability, err := s.scrapeAvailability(ctx, variantURL)
		if err != nil {
			return nil, err
		}
		results = append(results, Product{
			Name:         name,
			Prices:       prices,
			URL:          variantURL,
			Availability: availability,
		})
	}
	return results, nil
}

func requiredText(raw json.RawMessage, field string) (string, error) {
	value := strings.TrimSpace(jsonText(raw))
	if value == "" {
		return "", fmt.Errorf("missing required field: %s", field)
	}
	return value, nil
}

func jsonText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err == nil {
		switch value := value.(type) {
		case nil:
			return ""
		case string:
			return value
		case json.Number:
			return value.String()
		case bool:
			return strconv.FormatBool(value)
		}
	}
	return ""
}

func summarizePrice(variant rawVariant, productName string) (PriceSummary, error) {
	variantID, err := requiredText(variant.ID, "id")
	if err != nil {
		return PriceSummary{}, fmt.Errorf("SAIL product %q: %w", productName, err)
	}
	variantTitle, err := requiredText(variant.Title, "variant title")
	if err != nil {
		return PriceSummary{}, fmt.Errorf("SAIL product %q: %w", productName, err)
	}
	price, err := readPrice(variant.Price, productName, variantTitle)
	if err != nil {
		return PriceSummary{}, err
	}
	if price != nil && price.Sign() < 0 {
		return PriceSummary{}, fmt.Errorf("negative SAIL price for product: %s", productName)
	}
	compareAtPrice, err := readPrice(variant.CompareAtPrice, productName, variantTitle)
	if err != nil {
		return PriceSummary{}, err
	}
	result := PriceSummary{
		VariantID:    variantID,
		VariantTitle: variantTitle,
	}
	if price == nil || price.Sign() == 0 {
		return result, nil
	}
	result.ProductPrice = price
	if compareAtPrice != nil && compareAtPrice.Cmp(price) > 0 {
		result.OriginalPrice = compareAtPrice
		result.SalePrice = new(big.Rat).Set(price)
		result.Savings = new(big.Rat).Sub(compareAtPrice, price)
	}
	return result, nil
}

func readPrice(raw json.RawMessage, productName, variantName string) (*big.Rat, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var decoded any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		return nil, fmt.Errorf("invalid SAIL price for product %s, variant %s: %w", productName, variantName, err)
	}
	var value string
	switch decoded := decoded.(type) {
	case nil:
		return nil, nil
	case string:
		value = strings.TrimSpace(decoded)
	case json.Number:
		value = decoded.String()
	default:
		return nil, fmt.Errorf("invalid SAIL price for product %s, variant %s", productName, variantName)
	}
	if value == "" {
		return nil, nil
	}
	price, ok := new(big.Rat).SetString(value)
	if !ok {
		return nil, fmt.Errorf("invalid SAIL price for product %s, variant %s", productName, variantName)
	}
	return price, nil
}

func (s *Scraper) scrapeAvailability(ctx context.Context, requestURL string) (AvailabilitySpecs, error) {
	body, err := s.fetch(ctx, requestURL)
	if err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("fetch SAIL product availability from %s: %w", requestURL, err)
	}
	availability, err := parseAvailability(body)
	if err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("%s: %w", requestURL, err)
	}
	return availability, nil
}

func parseAvailability(body []byte) (AvailabilitySpecs, error) {
	document, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("parse SAIL availability HTML: %w", err)
	}

	var deliveryStatus *html.Node
	var locations []*html.Node
	walk(document, func(node *html.Node) {
		if hasClass(node, "pickup-availability__column-shipping") && deliveryStatus == nil {
			deliveryStatus = findDescendantClass(node, "pickup-location__text")
		}
		if hasClass(node, "pickup-location__wrapper") {
			locations = append(locations, node)
		}
	})
	if deliveryStatus == nil {
		return AvailabilitySpecs{}, fmt.Errorf("online delivery availability was not found")
	}
	if len(locations) == 0 {
		return AvailabilitySpecs{}, fmt.Errorf("store availability was not found")
	}

	result := AvailabilitySpecs{
		StoreSpecificAvailability: make(map[string]string),
		PickupAvailability:        make(map[string]string),
		OnlineDelivery:            strings.EqualFold(strings.TrimSpace(textContent(deliveryStatus)), "Available"),
	}
	for _, location := range locations {
		storeName := strings.TrimSpace(attribute(location, "data-location-name"))
		statuses := descendantsWithClass(location, "location__availability-wrapper")
		if storeName == "" || len(statuses) < 2 {
			return AvailabilitySpecs{}, fmt.Errorf("incomplete availability data for a store")
		}
		if _, exists := result.PickupAvailability[storeName]; !exists {
			result.StoreOrder = append(result.StoreOrder, storeName)
		}
		result.PickupAvailability[storeName] = strings.TrimSpace(textContent(statuses[0]))
		result.StoreSpecificAvailability[storeName] = strings.TrimSpace(textContent(statuses[1]))
	}
	return result, nil
}

func (s *Scraper) fetch(ctx context.Context, requestURL string) ([]byte, error) {
	if err := s.waitForRequestInterval(ctx); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return body, nil
}

func (s *Scraper) waitForRequestInterval(ctx context.Context) error {
	s.requestMu.Lock()
	defer s.requestMu.Unlock()
	if !s.lastStarted.IsZero() {
		wait := s.minInterval - time.Since(s.lastStarted)
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	s.lastStarted = time.Now()
	return nil
}

func walk(root *html.Node, visit func(*html.Node)) {
	if root == nil {
		return
	}
	visit(root)
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}

func hasClass(node *html.Node, class string) bool {
	if node == nil {
		return false
	}
	for _, attribute := range node.Attr {
		if attribute.Key == "class" {
			for _, value := range strings.Fields(attribute.Val) {
				if value == class {
					return true
				}
			}
		}
	}
	return false
}

func attribute(node *html.Node, name string) string {
	if node == nil {
		return ""
	}
	for _, attribute := range node.Attr {
		if attribute.Key == name {
			return attribute.Val
		}
	}
	return ""
}

func findDescendantClass(root *html.Node, class string) *html.Node {
	var found *html.Node
	for child := root.FirstChild; child != nil && found == nil; child = child.NextSibling {
		if hasClass(child, class) {
			return child
		}
		found = findDescendantClass(child, class)
	}
	return found
}

func descendantsWithClass(root *html.Node, class string) []*html.Node {
	var found []*html.Node
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if hasClass(child, class) {
			found = append(found, child)
		}
		found = append(found, descendantsWithClass(child, class)...)
	}
	return found
}

func textContent(root *html.Node) string {
	var text strings.Builder
	var collect func(*html.Node)
	collect = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(root)
	return strings.Join(strings.Fields(text.String()), " ")
}
