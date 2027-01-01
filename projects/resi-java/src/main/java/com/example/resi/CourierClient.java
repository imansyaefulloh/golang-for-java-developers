package com.example.resi;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

/** Sends requests to the courier. */
final class CourierClient implements Tracker {
    private final HttpClient http = HttpClient.newHttpClient();
    private final String address;
    private final String key;

    CourierClient(String address, String key) {
        this.address = address;
        this.key = key;
    }

    /** Returns what the courier knows about a parcel, as JSON. */
    @Override
    public String track(String number) throws IOException, InterruptedException {
        var request = HttpRequest.newBuilder(URI.create(address + "/v1/parcels/" + number))
                .header("Authorization", "Bearer " + key)
                .build();
        var response = http.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new IOException("the courier answered " + response.statusCode());
        }
        return response.body();
    }
}
