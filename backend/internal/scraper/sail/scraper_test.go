package sail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScrapeCategoryReturnsVariantPriceAndAvailability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/collections/fishing-rods/products.json":
			if request.URL.Query().Get("page") == "1" {
				fmt.Fprint(writer, `{"products":[{"title":"Test rod","handle":"test-rod","variants":[{"id":123,"title":"7 ft","price":"12.50","compare_at_price":"15.00"}]}]}`)
				return
			}
			fmt.Fprint(writer, `{"products":[]}`)
		case "/en-ca/products/test-rod":
			fmt.Fprint(writer, `<div class="pickup-availability__column-shipping"><span class="pickup-location__text">Available</span></div><div class="pickup-location__wrapper" data-location-name="Winnipeg"><span class="location__availability-wrapper">Pickup today</span><span class="location__availability-wrapper">In stock</span></div>`)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	scraper := newScraper(server.Client(), 0)
	scraper.baseURL = server.URL + "/collections/"
	scraper.baseSiteURL = server.URL
	products, err := scraper.ScrapeCategory(context.Background(), string(FishingRods))
	if err != nil {
		t.Fatalf("ScrapeCategory returned error: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("got %d products, want 1", len(products))
	}

	product := products[0]
	if product.Name != "Test rod" || product.Prices.VariantID != "123" {
		t.Fatalf("unexpected product identity: %#v", product)
	}
	if got := product.Prices.SalePrice.RatString(); got != "25/2" {
		t.Fatalf("sale price = %s, want 25/2", got)
	}
	if got := product.Prices.Savings.RatString(); got != "5/2" {
		t.Fatalf("savings = %s, want 5/2", got)
	}
	if !product.Availability.OnlineDelivery {
		t.Fatal("online delivery should be available")
	}
	if got := product.Availability.PickupAvailability["Winnipeg"]; got != "Pickup today" {
		t.Fatalf("pickup availability = %q", got)
	}
	if got := product.Availability.StoreSpecificAvailability["Winnipeg"]; got != "In stock" {
		t.Fatalf("store availability = %q", got)
	}
	if len(product.Availability.StoreOrder) != 1 || product.Availability.StoreOrder[0] != "Winnipeg" {
		t.Fatalf("store order = %#v", product.Availability.StoreOrder)
	}
}

func TestScrapeCategoryRejectsUnsupportedCategory(t *testing.T) {
	_, err := New(nil).ScrapeCategory(context.Background(), "unknown")
	if err == nil {
		t.Fatal("expected unsupported category error")
	}
}

func TestWaitForRequestIntervalCanBeCancelled(t *testing.T) {
	scraper := newScraper(http.DefaultClient, time.Hour)
	scraper.lastStarted = time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := scraper.waitForRequestInterval(ctx); err == nil {
		t.Fatal("expected context cancellation")
	}
}

func TestSummarizePriceRejectsNonNumericValues(t *testing.T) {
	_, err := summarizePrice(rawVariant{
		ID:    json.RawMessage(`"1"`),
		Title: json.RawMessage(`"variant"`),
		Price: json.RawMessage(`true`),
	}, "product")
	if err == nil {
		t.Fatal("expected invalid price error")
	}
}
