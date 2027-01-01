package com.example.resi;

final class Price {
    private Price() {}

    /** Costs 5 for each kilogram that was started. The weight must be above 0. */
    static int of(int grams) {
        return (grams + 999) / 1000 * 5;
    }
}
