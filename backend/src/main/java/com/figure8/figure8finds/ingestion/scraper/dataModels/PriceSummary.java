package com.figure8.figure8finds.ingestion.scraper.dataModels;

import java.math.BigDecimal;

// A record to hold the price summary of a product and its variants 
// Length & power create variants of a rod model
// Baitcasting & spinning, sizes and gear ratios create variants of a reel model
public record PriceSummary(
        String variantId,
        String variantTitle,
        BigDecimal productPrice,
        BigDecimal originalPrice,
        BigDecimal salePrice,
        BigDecimal savings) {
}






