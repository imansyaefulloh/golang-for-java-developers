package com.example.shop;

/** Takes our parcels. */
public interface Courier {
    /** Announces a parcel, and returns its number. */
    String create(String name);
}
