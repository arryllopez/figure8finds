package com.figure8.figure8finds.ingestion.scraper.sail;

import java.math.BigDecimal;
import java.math.RoundingMode;

import org.springframework.stereotype.Component;

import com.microsoft.playwright.Browser;
import com.microsoft.playwright.BrowserType;
import com.microsoft.playwright.Locator;
import com.microsoft.playwright.Page;
import com.microsoft.playwright.Playwright;
import com.microsoft.playwright.options.WaitUntilState;

@Component
public class SailScraper {
    private static final String BASE_URL = "https://www.sail.ca/en-ca/collections/";

    // @Scheduled(cron = "0 0 0 * * ?") // Runs every day at midnight (to be
    // determined)
    public void scrape() {
        scrapeSailFishingRods();
        // scrapeSailFishingReels();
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

    private void scrapeCategory(String url) {
        try (Playwright playwright = Playwright.create()) {
            Browser browser = playwright.chromium().launch(new BrowserType.LaunchOptions().setHeadless(true));
            Page page = browser.newPage();
            for (int i = 1; i <= 10; i++) { // Scrape first 10 pages of the category
                String paginatedUrl = url + "?page=" + i;
                page.navigate(paginatedUrl,
                        new Page.NavigateOptions().setWaitUntil(WaitUntilState.DOMCONTENTLOADED).setTimeout(60_000));
                Locator products = page.locator("a.ss__product-card-custom");
                products.first().waitFor();
                for (int j = 0; j < products.count(); j++) {
                    String productNameResult;
                    String productPriceResult;
                    String originalPriceResult;
                    String salePriceResult;
                    String productUrlResult;

                    Locator product = products.nth(j);
                    Locator salePrice = product.locator(".ss__price--sale"); // class for products on sale (new price)
                    Locator originalPrice = product.locator(".ss__price--compare"); // old price for products on sale
                    Locator regularPrice = product.locator(".ss__price"); // class for products not on sale
                    Locator productName = product.locator(".ss__product-name");

                    productNameResult = productName.first().innerText().trim();
                    if (salePrice.count() > 0) {
                        salePriceResult = salePrice.first().innerText().trim();
                        productPriceResult = salePriceResult;
                        if (originalPrice.count() > 0) {
                            originalPriceResult = originalPrice.first().innerText().trim();
                        } else {
                            originalPriceResult = "Unavailable";
                            System.err.println("No original price found for product: " + productNameResult);
                        }
                    } else if (regularPrice.count() > 0) {
                        productPriceResult = regularPrice.first().innerText().trim();
                        originalPriceResult = "Unavailable";
                        salePriceResult = "Unavailable";
                    } else {
                        productPriceResult = "Unavailable";
                        originalPriceResult = "Unavailable";
                        salePriceResult = "Unavailable";
                        System.err.println("No prices found for product: " + productNameResult);
                    }
                    productUrlResult = product.getAttribute("href");

                    formatDetails(productNameResult, productPriceResult, originalPriceResult, salePriceResult,
                            productUrlResult);
                }
            }
            browser.close();
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    private void formatDetails(String productName, String productPrice, String originalPrice, String salePrice,
            String productUrl) {
        boolean onSale = isAvailable(originalPrice);
        StringBuilder output = new StringBuilder()
                .append("Product Name: ").append(productName).append(System.lineSeparator());

        if (onSale) {
            output.append("Original Price: ").append(originalPrice).append(System.lineSeparator())
                    .append("Sale Price: ").append(salePrice).append(System.lineSeparator());

            if (isAvailable(salePrice)) {
                try {
                    BigDecimal savings = parsePrice(originalPrice).subtract(parsePrice(salePrice));
                    if (savings.signum() > 0) {
                        output.append("Savings: $")
                                .append(savings.setScale(2, RoundingMode.HALF_UP).toPlainString())
                                .append(System.lineSeparator());
                    } else {
                        output.append("Savings: Unavailable").append(System.lineSeparator());
                        System.err.println("Sale price is not below regular price for product: " + productName);
                    }
                } catch (NumberFormatException e) {
                    output.append("Savings: Unavailable").append(System.lineSeparator());
                    System.err.println("Could not calculate savings for product: " + productName);
                }
            } else {
                output.append("Savings: Unavailable").append(System.lineSeparator());
                System.err.println("Sale price missing for product with an original price: " + productName);
            }
        } else if (isAvailable(salePrice)) {
            output.append("Sale Price: ").append(salePrice).append(System.lineSeparator())
                    .append("Original Price: Unavailable").append(System.lineSeparator())
                    .append("Savings: Unavailable").append(System.lineSeparator());
            System.err.println("Sale price found without an original price for product: " + productName);
        } else {
            output.append("Price: ").append(productPrice).append(System.lineSeparator())
                    .append("Status: Not on sale").append(System.lineSeparator());
        }

        output.append("Product URL: ").append(productUrl).append(System.lineSeparator())
                .append("---------------------------");
        System.out.println(output);
    }

    private boolean isAvailable(String price) {
        return price != null && !price.isBlank() && !price.equalsIgnoreCase("Unavailable");
    }

    private BigDecimal parsePrice(String price) {
        String numericPrice = price.replaceAll("[^\\d.]", "");
        if (numericPrice.isEmpty()) {
            throw new NumberFormatException("Price contains no numeric value: " + price);
        }
        return new BigDecimal(numericPrice);
    }

    public static void main(String[] args) {
        SailScraper scraper = new SailScraper();
        scraper.scrape();
    }
}
