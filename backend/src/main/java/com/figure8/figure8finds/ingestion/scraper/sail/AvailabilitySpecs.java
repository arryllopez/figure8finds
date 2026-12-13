package com.figure8.figure8finds.ingestion.scraper.sail;

import java.util.Map;

public record AvailabilitySpecs(
    Map<String, String> storeSpecificAvailability,
    Map<String, String> pickupAvailability,
    boolean onlineDelivery
) {}