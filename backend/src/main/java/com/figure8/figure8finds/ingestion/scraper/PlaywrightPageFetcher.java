package com.figure8.figure8finds.ingestion.scraper;

import org.springframework.stereotype.Component;

import com.microsoft.playwright.Browser;
import com.microsoft.playwright.BrowserType;
import com.microsoft.playwright.Locator;
import com.microsoft.playwright.Page;
import com.microsoft.playwright.Playwright;
import com.microsoft.playwright.options.WaitUntilState;

@Component
public class PlaywrightPageFetcher {
    public String fetchRenderedHtml(String url, String contentSelector) {
        try (Playwright playwright = Playwright.create()) {
            Browser browser = playwright.chromium().launch(new BrowserType.LaunchOptions().setHeadless(true));
            try {
                Page page = browser.newPage();
                page.navigate(url, new Page.NavigateOptions()
                        .setWaitUntil(WaitUntilState.DOMCONTENTLOADED)
                        .setTimeout(60_000));
                page.locator(contentSelector).first().waitFor(new Locator.WaitForOptions().setTimeout(10_000));
                return page.content();
            } finally {
                browser.close();
            }
        }
    }
}
