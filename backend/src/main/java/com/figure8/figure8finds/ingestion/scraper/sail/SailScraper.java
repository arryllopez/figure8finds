package com.figure8.figure8finds.ingestion.scraper.sail;

import java.io.IOException;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.TreeSet;

import org.jsoup.Jsoup;
import org.jsoup.nodes.Document;
import org.jsoup.nodes.Element;
import org.jsoup.select.Elements;
import org.springframework.stereotype.Component;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;

import com.figure8.figure8finds.ingestion.scraper.RetailerScraper;

@Component
public class SailScraper implements RetailerScraper {
    private static final String BASE_URL = "https://www.sail.ca/en-ca/collections/";
    private static final String BASE_SITE_URL = "https://www.sail.ca";
    private static final int API_PAGE_SIZE = 25; // 25 items per page loaded via api
    private static final int MAX_CATEGORY_PAGES = 10; // 10 pages load on the site on default
    private static final int REQUEST_TIMEOUT_MILLIS = 60_000;
    private static final String USER_AGENT = "Mozilla/5.0";

    private final ObjectMapper objectMapper = new ObjectMapper();

    public void scrape() {
        scrapeSailFishingRods();
        scrapeSailFishingReels();
        // scrapeSailFishingLures();
        // scrapeSailFishingAccessories();
        // scrapeSailClothing();
    }

    private void scrapeSailFishingRods() {
        String url = BASE_URL + "fishing-rods";
        scrapeCategory(url);
    }

    private void scrapeSailFishingReels() {
        String url = BASE_URL + "fishing-reels";
        scrapeCategory(url);
    }

    private void scrapeSailFishingLures() {
        String url = BASE_URL + "fishing-lures";
        scrapeCategory(url);
    }

    private void scrapeSailFishingAccessories() {
        String url = BASE_URL + "fishing-accessories";
        scrapeCategory(url);
    }

    private void scrapeSailClothing() {
        String url = BASE_URL + "clothing";
        scrapeCategory(url);
    }

    @Override
    public void scrape(String categoryUrl) {
        if (categoryUrl == null || !categoryUrl.startsWith(BASE_URL)) {
            throw new IllegalArgumentException("Expected a SAIL collection URL: " + categoryUrl);
        }
        scrapeCategory(categoryUrl);
    }

    private availabilitySpecs scrapeAvailability(String url) {
        Document page;
        try {
            page = Jsoup.connect(url)
                    .userAgent(USER_AGENT)
                    .timeout(REQUEST_TIMEOUT_MILLIS)
                    .maxBodySize(0)
                    .get();
        } catch (IOException e) {
            throw new IllegalStateException("Failed to fetch SAIL product availability from " + url, e);
        }

        Element deliveryStatus = page.selectFirst(
                ".pickup-availability__column-shipping .pickup-location__text");
        if (deliveryStatus == null) {
            throw new IllegalStateException("Online delivery availability was not found for " + url);
        }
        boolean onlineDelivery = deliveryStatus.text().trim().equalsIgnoreCase("Available");

        Map<String, String> storeSpecificAvailability = new LinkedHashMap<>();
        Map<String, String> pickupAvailability = new LinkedHashMap<>();
        Elements locations = page.select(".pickup-location__wrapper");
        if (locations.isEmpty()) {
            throw new IllegalStateException("Store availability was not found for " + url);
        }
        for (Element location : locations) {
            String storeName = location.attr("data-location-name").trim();
            Elements statuses = location.select(".location__availability-wrapper");
            if (storeName.isEmpty() || statuses.size() < 2) {
                throw new IllegalStateException("Incomplete availability data for a store at " + url);
            }

            pickupAvailability.put(storeName, statuses.get(0).text().trim());
            storeSpecificAvailability.put(storeName, statuses.get(1).text().trim());
        }

        return new availabilitySpecs(storeSpecificAvailability, pickupAvailability, onlineDelivery);
    }

    // Main scrape method which invokes the scraping of cateo
    private void scrapeCategory(String url) {
        for (int page = 1; page <= MAX_CATEGORY_PAGES; page++) {
            String productsUrl = url + "/products.json?limit=" + API_PAGE_SIZE + "&page=" + page;
            JsonNode products = fetchProducts(productsUrl);
            if (products.isEmpty()) {
                break;
            }
            for (JsonNode product : products) {
                scrapeProduct(product);
            }
        }
    }

    private JsonNode fetchProducts(String url) {
        String responseBody;
        try {
            responseBody = Jsoup.connect(url)
                    .userAgent(USER_AGENT)
                    .ignoreContentType(true)
                    .timeout(REQUEST_TIMEOUT_MILLIS)
                    .maxBodySize(0)
                    .execute()
                    .body();
        } catch (IOException e) {
            throw new IllegalStateException("Failed to fetch SAIL products from " + url, e);
        }

        JsonNode response;
        try {
            response = objectMapper.readTree(responseBody);
        } catch (JsonProcessingException e) {
            throw new IllegalStateException("Failed to parse SAIL product response from " + url, e);
        }
        if (response == null || !response.path("products").isArray()) {
            throw new IllegalStateException("SAIL product response did not contain a products array: " + url);
        }
        return response.path("products");
    }

    private void scrapeProduct(JsonNode product) {
        String productName = requiredText(product, "title");
        String handle = requiredText(product, "handle");
        String productUrl = BASE_SITE_URL + "/en-ca/products/" + handle;
        PriceSummary prices = summarizePrices(product, productName);
        if (!isAvailable(prices.productPrice()) && !isAvailable(prices.salePrice())) {
            System.err.println("No prices found for product: " + productName);
        }

        availabilitySpecs availability = scrapeAvailability(productUrl);
        formatDetails(productName, prices.productPrice(), prices.originalPrice(), prices.salePrice(),
                prices.savings(), productUrl, availability);
    }

    private String requiredText(JsonNode node, String field) {
        String value = node.path(field).asText("").trim();
        if (value.isEmpty()) {
            throw new IllegalStateException("SAIL product is missing required field: " + field);
        }
        return value;
    }

    private PriceSummary summarizePrices(JsonNode product, String productName) {
        JsonNode variants = product.path("variants");
        if (!variants.isArray()) {
            throw new IllegalStateException("SAIL product has no variants array: " + productName);
        }

        TreeSet<BigDecimal> productPrices = new TreeSet<>();
        TreeSet<BigDecimal> salePrices = new TreeSet<>();
        TreeSet<BigDecimal> originalPrices = new TreeSet<>();
        TreeSet<BigDecimal> savings = new TreeSet<>();

        for (JsonNode variant : variants) {
            String variantName = variant.path("title").asText("unknown");
            BigDecimal price = readPrice(variant.path("price"), productName, variantName);
            if (price == null || price.signum() == 0) {
                continue;
            }
            if (price.signum() < 0) {
                throw new IllegalStateException("Negative SAIL price for product: " + productName);
            }
            productPrices.add(price);

            BigDecimal compareAtPrice = readPrice(variant.path("compare_at_price"), productName, variantName);
            if (compareAtPrice != null && compareAtPrice.compareTo(price) > 0) {
                salePrices.add(price);
                originalPrices.add(compareAtPrice);
                savings.add(compareAtPrice.subtract(price));
            }
        }

        if (!salePrices.isEmpty()) {
            return new PriceSummary(
                    formatPriceRange(salePrices),
                    formatPriceRange(originalPrices),
                    formatPriceRange(salePrices),
                    formatPriceRange(savings));
        }
        return new PriceSummary(formatPriceRange(productPrices), "Unavailable", "Unavailable", "Unavailable");
    }

    private BigDecimal readPrice(JsonNode value, String productName, String variantName) {
        if (value == null || value.isMissingNode() || value.isNull() || value.asText().isBlank()) {
            return null;
        }
        try {
            return new BigDecimal(value.asText());
        } catch (NumberFormatException e) {
            throw new IllegalStateException(
                    "Invalid SAIL price for product " + productName + ", variant " + variantName, e);
        }
    }

    private String formatPriceRange(TreeSet<BigDecimal> prices) {
        if (prices.isEmpty()) {
            return "Unavailable";
        }
        String minimum = formatPrice(prices.first());
        if (prices.size() == 1) {
            return minimum;
        }
        return minimum + " - " + formatPrice(prices.last());
    }

    private String formatPrice(BigDecimal price) {
        return "$" + price.setScale(2, RoundingMode.HALF_UP).toPlainString();
    }

    private void formatDetails(String productName, String productPrice, String originalPrice, String salePrice,
            String savings, String productUrl, availabilitySpecs availability) {
        boolean onSale = isAvailable(originalPrice) && isAvailable(salePrice);
        StringBuilder output = new StringBuilder()
                .append("Product Name: ").append(productName).append(System.lineSeparator());

        if (onSale) {
            output.append("Original Price: ").append(originalPrice).append(System.lineSeparator())
                    .append("Sale Price: ").append(salePrice).append(System.lineSeparator())
                    .append("Savings: ").append(savings).append(System.lineSeparator());
        } else {
            output.append("Price: ").append(productPrice).append(System.lineSeparator())
                    .append("Status: Not on sale").append(System.lineSeparator());
        }

        output.append("Online delivery: ")
                .append(availability.isOnlineDelivery() ? "Available" : "Unavailable")
                .append(System.lineSeparator())
                .append("Pickup availability by store:").append(System.lineSeparator());
        availability.getPickupAvailability().forEach((store, status) -> output
                .append("  ").append(store).append(": ").append(status).append(System.lineSeparator()));
        output.append("In-store availability by store:").append(System.lineSeparator());
        availability.getStoreSpecificAvailability().forEach((store, status) -> output
                .append("  ").append(store).append(": ").append(status).append(System.lineSeparator()));
        output.append("Product URL: ").append(productUrl).append(System.lineSeparator())
                .append("---------------------------");
        System.out.println(output);
    }

    private record PriceSummary(String productPrice, String originalPrice, String salePrice, String savings) {
    }

    private boolean isAvailable(String price) {
        return price != null && !price.isBlank() && !price.equalsIgnoreCase("Unavailable");
    }

    public static void main(String[] args) {
        SailScraper scraper = new SailScraper();
        scraper.scrape();
    }
}
