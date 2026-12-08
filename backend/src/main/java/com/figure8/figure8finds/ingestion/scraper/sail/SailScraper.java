package com.figure8.figure8finds.ingestion.scraper.sail;

import org.jsoup.Jsoup;
import org.jsoup.nodes.Document;
import java.io.IOException;
import org.springframework.stereotype.Component;
import org.springframework.scheduling.annotation.Scheduled;

@Component
public class SailScraper {
    private static final String BASE_URL = "https://www.sail.ca/en-ca/collections/";

    // @Scheduled(cron = "0 0 0 * * ?") // Runs every day at midnight (to be
    // determined)
    public void scrape() {
        scrapeSailFishingRods();
        scrapeSailFishingReels();
        scrapeSailFishingLures();
        scrapeSailFishingAccessories();
        scrapeSailClothing();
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
        try {
        Document doc = Jsoup.connect(url).get();
            System.out.println("Fetched " + doc.title() + " from " + url);
        } catch (IOException e) {
            System.err.println("Error fetching " + url + ": " + e.getMessage());
        }
    }
}
