package com.example.shop;

import java.time.Instant;
import java.time.ZoneId;

/** A parcel that the shop has sent. */
public record Shipment(String number, String name, String status, Instant created) {
    private static final ZoneId ZONE = ZoneId.of("Asia/Jakarta");

    /** A parcel arrives on the third day after it was sent. */
    public boolean late(Instant now) {
        var lastDay = created.atZone(ZONE).toLocalDate().plusDays(3);
        return !status.equals("delivered") && now.atZone(ZONE).toLocalDate().isAfter(lastDay);
    }
}
