package com.figure8.figure8finds.ingestion.scraper.sail;

import java.util.Map;

public class availabilitySpecs {
    private Map<String, String> storeSpecificAvailability;
    private Map<String, String> pickupAvailability;
    private boolean onlineDelivery;

    //constructor 
    public availabilitySpecs(
            Map<String, String> storeSpecificAvailability,
            Map<String, String> pickupAvailability,
            boolean onlineDelivery) {
        this.storeSpecificAvailability = storeSpecificAvailability;
        this.pickupAvailability = pickupAvailability;
        this.onlineDelivery = onlineDelivery;
    }

    // getters
    public Map<String,String> getStoreSpecificAvailability() { 
        return storeSpecificAvailability;
    }

    public Map<String,String> getPickupAvailability() { 
        return pickupAvailability;
    }

    public boolean isOnlineDelivery() { 
        return onlineDelivery;
    }
}
