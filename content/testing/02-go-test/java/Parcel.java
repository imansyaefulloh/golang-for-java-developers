class Parcel {
    /** Tells whether a text looks like a tracking number. */
    static boolean valid(String number) {
        return number.matches("RSI[0-9]{9}");
    }
}
