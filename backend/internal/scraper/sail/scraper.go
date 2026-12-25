package sail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	rendered "github.com/arryllopez/figure8finds/backend/internal/scraper/playwright"
	"golang.org/x/net/html"
)

const (
	maxCategoryPages    = 10
	productCardSelector = "#ResultsList a.ss__product-card-custom"
	deliverySelector    = ".pickup-availability__column-shipping"
	storeSelector       = ".pickup-location__wrapper"
	productCardDataJS   = `() => JSON.stringify(Array.from(document.querySelectorAll("#ResultsList a.ss__product-card-custom")).map(card => {
		const text = selector => card.querySelector(selector)?.textContent?.trim() ?? "";
		const variant = card.querySelector(".ss__swatch.active img[title]");
		return {
			name: card.querySelector(".ss__product-name")?.textContent?.trim() ?? "",
			url: card.href || card.querySelector(".ss__product-card-link")?.href || "",
			variantTitle: variant?.title ?? "",
			price: text(".ss__price"),
			salePrice: text(".ss__price--sale"),
			originalPrice: text(".ss__price--compare, .ss__price--regular, .ss__price--was")
		};
	}))`
	minRequestInterval = 2 * time.Second
)

var displayPricePattern = regexp.MustCompile(`\d[\d,]*(?:\.\d{1,2})?`)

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
	baseURL     string
	baseSiteURL string
	minInterval time.Duration
	lastStarted time.Time
	requestMu   sync.Mutex
	newSession  func() (rendered.PageSession, error)
}

func New() *Scraper {
	return newScraper(minRequestInterval)
}

func newScraper(interval time.Duration) *Scraper {
	return &Scraper{
		baseURL:     "https://www.sail.ca/en-ca/collections/",
		baseSiteURL: "https://www.sail.ca",
		minInterval: interval,
		newSession:  rendered.NewSession,
	}
}

func (s *Scraper) Scrape(ctx context.Context) ([]Product, error) {
	return s.ScrapeCategory(ctx, string(FishingRods))
}

func (s *Scraper) ScrapeCategory(ctx context.Context, category string) (products []Product, err error) {
	if !isSupportedCategory(Category(category)) {
		return nil, fmt.Errorf("unsupported SAIL category %q", category)
	}
	session, err := s.newSession()
	if err != nil {
		return nil, fmt.Errorf("start SAIL Playwright session: %w", err)
	}
	defer func() {
		if closeErr := session.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close SAIL Playwright session: %w", closeErr))
		}
	}()

	collectionURL := s.baseURL + category
	for page := 1; page <= maxCategoryPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := s.waitForRequestInterval(ctx); err != nil {
			return nil, err
		}
		productsURL, err := collectionPageURL(collectionURL, page)
		if err != nil {
			return nil, err
		}
		if err := session.NavigateAndWait(productsURL, productCardSelector); err != nil {
			return nil, fmt.Errorf("fetch SAIL collection page %d from %s: %w", page, productsURL, err)
		}
		renderedCards, err := session.Evaluate(productCardDataJS)
		if err != nil {
			return nil, fmt.Errorf("read SAIL product cards from %s: %w", productsURL, err)
		}
		items, err := parseRenderedProductCards(renderedCards, s.baseSiteURL)
		if err != nil {
			return nil, fmt.Errorf("parse SAIL collection page %d from %s: %w", page, productsURL, err)
		}
		if len(items) == 0 {
			break
		}
		for _, item := range items {
			scraped, err := s.scrapeProduct(ctx, session, item)
			if err != nil {
				return nil, err
			}
			products = append(products, scraped...)
		}
	}
	return products, nil
}

func collectionPageURL(collectionURL string, page int) (string, error) {
	parsed, err := url.Parse(collectionURL)
	if err != nil {
		return "", fmt.Errorf("parse SAIL collection URL: %w", err)
	}
	query := parsed.Query()
	query.Set("page", strconv.Itoa(page))
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func isSupportedCategory(category Category) bool {
	for _, supported := range categories {
		if category == supported {
			return true
		}
	}
	return false
}

type productCard struct {
	Name          string
	URL           string
	VariantID     string
	VariantTitle  string
	ProductPrice  *big.Rat
	OriginalPrice *big.Rat
	SalePrice     *big.Rat
}

type renderedProductCard struct {
	Name          string `json:"name"`
	URL           string `json:"url"`
	VariantTitle  string `json:"variantTitle"`
	Price         string `json:"price"`
	SalePrice     string `json:"salePrice"`
	OriginalPrice string `json:"originalPrice"`
}

func parseRenderedProductCards(value any, baseSiteURL string) ([]productCard, error) {
	encoded, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("Playwright returned %T for rendered product cards, want JSON string", value)
	}
	var renderedCards []renderedProductCard
	if err := json.Unmarshal([]byte(encoded), &renderedCards); err != nil {
		return nil, fmt.Errorf("decode rendered SAIL product cards: %w", err)
	}
	cards := make([]productCard, 0, len(renderedCards))
	for _, renderedCard := range renderedCards {
		card, err := parseRenderedProductCard(renderedCard, baseSiteURL)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func parseRenderedProductCard(renderedCard renderedProductCard, baseSiteURL string) (productCard, error) {
	name := strings.TrimSpace(renderedCard.Name)
	if name == "" {
		return productCard{}, fmt.Errorf("SAIL product card has no .ss__product-name")
	}
	productURL, err := absoluteProductURL(baseSiteURL, renderedCard.URL)
	if err != nil {
		return productCard{}, err
	}
	card := productCard{
		Name:         name,
		URL:          productURL,
		VariantID:    variantIDFromURL(productURL),
		VariantTitle: strings.TrimSpace(renderedCard.VariantTitle),
	}
	if card.VariantTitle == "" {
		card.VariantTitle = "Default Title"
	}
	if renderedCard.SalePrice != "" {
		card.SalePrice, err = displayPrice(renderedCard.SalePrice, name)
		if err != nil {
			return productCard{}, err
		}
		card.ProductPrice = card.SalePrice
		if renderedCard.OriginalPrice != "" {
			card.OriginalPrice, err = displayPrice(renderedCard.OriginalPrice, name)
			if err != nil {
				return productCard{}, err
			}
		}
	} else {
		card.ProductPrice, err = displayPrice(renderedCard.Price, name)
		if err != nil {
			return productCard{}, err
		}
	}
	if card.ProductPrice == nil || card.ProductPrice.Sign() <= 0 {
		return productCard{}, fmt.Errorf("SAIL product %q has an invalid displayed price", name)
	}
	if card.OriginalPrice != nil && card.SalePrice != nil && card.OriginalPrice.Cmp(card.SalePrice) <= 0 {
		card.OriginalPrice = nil
	}
	return card, nil
}

func variantIDFromURL(productURL string) string {
	parsed, err := url.Parse(productURL)
	if err != nil {
		return ""
	}
	return parsed.Query().Get("variant")
}

func displayPrice(text, productName string) (*big.Rat, error) {
	value := displayPricePattern.FindString(strings.ReplaceAll(text, ",", ""))
	if value == "" {
		return nil, fmt.Errorf("invalid displayed SAIL price for product %q: %q", productName, text)
	}
	price, ok := new(big.Rat).SetString(value)
	if !ok {
		return nil, fmt.Errorf("invalid displayed SAIL price for product %q: %q", productName, text)
	}
	return price, nil
}

func absoluteProductURL(baseSiteURL, href string) (string, error) {
	if strings.TrimSpace(href) == "" {
		return "", fmt.Errorf("SAIL product card has no href")
	}
	base, err := url.Parse(baseSiteURL)
	if err != nil {
		return "", fmt.Errorf("parse SAIL site URL: %w", err)
	}
	reference, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return "", fmt.Errorf("parse SAIL product URL %q: %w", href, err)
	}
	resolved := base.ResolveReference(reference)
	if resolved.Host != base.Host || (resolved.Scheme != "https" && resolved.Scheme != "http") {
		return "", fmt.Errorf("unexpected SAIL product URL %q", resolved.String())
	}
	return resolved.String(), nil
}

func (s *Scraper) scrapeProduct(ctx context.Context, session rendered.PageSession, card productCard) ([]Product, error) {
	productURL := card.URL
	if card.VariantID != "" {
		parsed, err := url.Parse(productURL)
		if err != nil {
			return nil, fmt.Errorf("parse SAIL product URL %s: %w", productURL, err)
		}
		query := parsed.Query()
		query.Set("variant", card.VariantID)
		parsed.RawQuery = query.Encode()
		productURL = parsed.String()
	}
	availability, err := s.scrapeAvailability(ctx, session, productURL)
	if err != nil {
		return nil, err
	}
	prices := PriceSummary{
		VariantID:     card.VariantID,
		VariantTitle:  card.VariantTitle,
		ProductPrice:  card.ProductPrice,
		OriginalPrice: card.OriginalPrice,
		SalePrice:     card.SalePrice,
	}
	if prices.OriginalPrice != nil && prices.SalePrice != nil {
		prices.Savings = new(big.Rat).Sub(prices.OriginalPrice, prices.SalePrice)
	}
	return []Product{{
		Name:         card.Name,
		Prices:       prices,
		URL:          productURL,
		Availability: availability,
	}}, nil
}

func (s *Scraper) scrapeAvailability(ctx context.Context, session rendered.PageSession, requestURL string) (AvailabilitySpecs, error) {
	if err := ctx.Err(); err != nil {
		return AvailabilitySpecs{}, err
	}
	if err := s.waitForRequestInterval(ctx); err != nil {
		return AvailabilitySpecs{}, err
	}
	if err := session.NavigateAndWait(requestURL, deliverySelector); err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("load SAIL product availability from %s: %w", requestURL, err)
	}
	if err := session.WaitForAttachedSelector(storeSelector); err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("wait for SAIL store availability at %s: %w", requestURL, err)
	}
	body, err := session.PageContent()
	if err != nil {
		return AvailabilitySpecs{}, fmt.Errorf("read SAIL product page %s: %w", requestURL, err)
	}
	availability, err := parseAvailability([]byte(body))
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
	if root == nil {
		return ""
	}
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
