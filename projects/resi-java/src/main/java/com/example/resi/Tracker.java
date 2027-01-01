package com.example.resi;

import java.io.IOException;

/** Knows where parcels are. */
interface Tracker {
    String track(String number) throws IOException, InterruptedException;
}
