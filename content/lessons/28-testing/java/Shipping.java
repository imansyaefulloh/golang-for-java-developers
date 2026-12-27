class Shipping {
    /** Returns the price for sending a parcel. */
    static int cost(int grams) {
        if (grams <= 0) {
            throw new IllegalArgumentException(
                    "a parcel must weigh something");
        }
        if (grams <= 500) return 3;
        if (grams <= 2000) return 7;
        return 12;
    }
}
