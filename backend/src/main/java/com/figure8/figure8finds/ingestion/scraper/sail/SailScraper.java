package com.figure8.figure8finds.ingestion.scraper.sail;

import java.io.IOException;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.util.LinkedHashMap;
import java.util.Map;

import org.jsoup.Connection;
import org.jsoup.Jsoup;
import org.jsoup.nodes.Document;
import org.jsoup.nodes.Element;
import org.jsoup.select.Elements;
import org.springframework.stereotype.Component;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.figure8.figure8finds.ingestion.scraper.dataModels.PriceSummary;



@Component
public class SailScraper {
    private static final String BASE_URL = "https://www.sail.ca/en-ca/collections/";
    private static final String BASE_SITE_URL = "https://www.sail.ca";
    private static final int API_PAGE_SIZE = 25; // 25 items per page loaded via api
    private static final int MAX_CATEGORY_PAGES = 10; // 10 pages load on the site on default
    private static final int REQUEST_TIMEOUT_MILLIS = 60_000;
    private static final long MIN_REQUEST_INTERVAL_MILLIS = 2_000;
    private static final String USER_AGENT = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/15.1 Safari/605.1.15";

    private final ObjectMapper objectMapper = new ObjectMapper();
    private long lastRequestStartedAtMillis;

    public void scrape() {
        scrapeSailFishingRods();
        // scrapeSailFishingReels();
         //scrapeSailFishingLures();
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
    private AvailabilitySpecs scrapeAvailability(String url) {
        Document page;
        try {
            waitForRequestInterval();
            Connection.Response httpResponse = Jsoup.connect(url)
                    .userAgent(USER_AGENT)
                    .ignoreHttpErrors(true)
                    .timeout(REQUEST_TIMEOUT_MILLIS)
                    .maxBodySize(0)
                    .execute();
            printResponseHeaders("SAIL availability", url, httpResponse);
            if (httpResponse.statusCode() < 200 || httpResponse.statusCode() >= 300) {
                throw new IllegalStateException(
                        "Failed to fetch SAIL product availability from " + url + ": HTTP "
                                + httpResponse.statusCode());
            }
            page = httpResponse.parse();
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

        return new AvailabilitySpecs(storeSpecificAvailability, pickupAvailability, onlineDelivery);
    }

    /**
     * Scrapes up to the configured number of pages from a SAIL collection.
     */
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

    /**
     * Fetches the products from the given URL.
     *
     * @param url The SAIL collection API URL for one page.
     * @return The JSON node containing the products.
     */
    private JsonNode fetchProducts(String url) {
        Connection.Response httpResponse;
        try {
            waitForRequestInterval();
            httpResponse = Jsoup.connect(url)
                    .userAgent(USER_AGENT)
                    .ignoreContentType(true)
                    .ignoreHttpErrors(true)
                    .timeout(REQUEST_TIMEOUT_MILLIS)
                    .maxBodySize(0)
                    .execute();
        } catch (IOException e) {
            throw new IllegalStateException("Failed to fetch SAIL products from " + url, e);
        }

        printResponseHeaders("SAIL products", url, httpResponse);
        if (httpResponse.statusCode() < 200 || httpResponse.statusCode() >= 300) {
            throw new IllegalStateException(
                    "Failed to fetch SAIL products from " + url + ": HTTP " + httpResponse.statusCode());
        }

        JsonNode responseJson;
        try {
            responseJson = objectMapper.readTree(httpResponse.body());
        } catch (JsonProcessingException e) {
            throw new IllegalStateException("Failed to parse SAIL product response from " + url, e);
        }
        if (responseJson == null || !responseJson.path("products").isArray()) {
            throw new IllegalStateException("SAIL product response did not contain a products array: " + url);
        }
        return responseJson.path("products");
    }

    private synchronized void waitForRequestInterval() {
        long waitMillis = MIN_REQUEST_INTERVAL_MILLIS
                - (System.currentTimeMillis() - lastRequestStartedAtMillis);
        if (lastRequestStartedAtMillis != 0 && waitMillis > 0) {
            try {
                Thread.sleep(waitMillis);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new IllegalStateException("Interrupted while waiting before the next SAIL request", e);
            }
        }
        lastRequestStartedAtMillis = System.currentTimeMillis();
    }

    private void printResponseHeaders(String requestType, String url, Connection.Response response) {
        System.out.println(requestType + " response: HTTP " + response.statusCode() + " for " + url);
        response.headers().forEach((name, value) -> {
            if (!name.equalsIgnoreCase("Set-Cookie") && !name.equalsIgnoreCase("Set-Cookie2")) {
                System.out.println(name + ": " + value);
            }
        });
    }

    private void scrapeProduct(JsonNode product) {
        String productName = requiredText(product, "title");
        String handle = requiredText(product, "handle");
        String productUrl = BASE_SITE_URL + "/en-ca/products/" + handle;
        JsonNode variants = product.path("variants");
        if (!variants.isArray() || variants.isEmpty()) {
            throw new IllegalStateException("SAIL product has no variants: " + productName);
        }

        for (JsonNode variant : variants) {
            PriceSummary prices = summarizePrice(variant, productName);
            String variantUrl = productUrl + "?variant=" + prices.variantId();
            AvailabilitySpecs availability = scrapeAvailability(variantUrl);
            formatDetails(productName, prices, variantUrl, availability);
        }
    }

    private String requiredText(JsonNode node, String field) {
        String value = node.path(field).asText("").trim();
        if (value.isEmpty()) {
            throw new IllegalStateException("SAIL product is missing required field: " + field);
        }
        return value;
    }

    private PriceSummary summarizePrice(JsonNode variant, String productName) {
        String variantId = requiredText(variant, "id");
        String variantTitle = requiredText(variant, "title");
        BigDecimal price = readPrice(variant.path("price"), productName, variantTitle);
        if (price != null && price.signum() < 0) {
            throw new IllegalStateException("Negative SAIL price for product: " + productName);
        }

        BigDecimal compareAtPrice = readPrice(variant.path("compare_at_price"), productName, variantTitle);
        if (price == null || price.signum() == 0) {
            return new PriceSummary(variantId, variantTitle, null, null, null, null);
        }
        if (compareAtPrice != null && compareAtPrice.compareTo(price) > 0) {
            return new PriceSummary(
                    variantId,
                    variantTitle,
                    price,
                    compareAtPrice,
                    price,
                    compareAtPrice.subtract(price));
        }
        return new PriceSummary(variantId, variantTitle, price, null, null, null);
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

    private String formatPrice(BigDecimal price) {
        return price == null ? "Unavailable" : "$" + price.setScale(2, RoundingMode.HALF_UP).toPlainString();
    }

    /**
     * Formats the details of a product.
     *
     * @param productName The name of the product.
     * @param prices The price summary for one product variant.
     * @param productUrl The URL of the product.
     * @param availability The availability information of the product.
     */
    private void formatDetails(String productName, PriceSummary prices, String productUrl,
            AvailabilitySpecs availability) {
        boolean onSale = prices.originalPrice() != null && prices.salePrice() != null;
        StringBuilder output = new StringBuilder()
                .append("Product Name: ").append(productName).append(System.lineSeparator())
                .append("Variant: ").append(prices.variantTitle()).append(System.lineSeparator());

        if (onSale) {
            output.append("Original Price: ").append(formatPrice(prices.originalPrice())).append(System.lineSeparator())
                    .append("Sale Price: ").append(formatPrice(prices.salePrice())).append(System.lineSeparator())
                    .append("Savings: ").append(formatPrice(prices.savings())).append(System.lineSeparator());
        } else {
            output.append("Price: ").append(formatPrice(prices.productPrice())).append(System.lineSeparator())
                    .append("Status: ")
                    .append(prices.productPrice() == null ? "Price unavailable" : "Not on sale")
                    .append(System.lineSeparator());
        }

        output.append("Online delivery: ")
                .append(availability.onlineDelivery() ? "Available" : "Unavailable")
                .append(System.lineSeparator())
                .append("Pickup availability by store:").append(System.lineSeparator());
        availability.pickupAvailability().forEach((store, status) -> output
                .append("  ").append(store).append(": ").append(status).append(System.lineSeparator()));
        output.append("In-store availability by store:").append(System.lineSeparator());
        availability.storeSpecificAvailability().forEach((store, status) -> output
                .append("  ").append(store).append(": ").append(status).append(System.lineSeparator()));
        output.append("Product URL: ").append(productUrl).append(System.lineSeparator())
                .append("---------------------------");
        System.out.println(output);
    }

    public static void main(String[] args) {
        SailScraper scraper = new SailScraper();
        scraper.scrape();
    }
}
