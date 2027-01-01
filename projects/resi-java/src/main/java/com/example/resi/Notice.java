package com.example.resi;

import java.io.IOException;

/** Tells customers where their parcels are. */
final class Notice {
    private final Tracker tracker;
    private final Sender sender;

    Notice(Tracker tracker, Sender sender) {
        this.tracker = tracker;
        this.sender = sender;
    }

    void update(String number, String phone) throws IOException, InterruptedException {
        sender.send(phone, "Your parcel " + number + ": " + tracker.track(number));
    }
}
