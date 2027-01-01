class Parcel {
    /** Checks a number, and returns it without spaces. */
    static String parse(String text) {
        String number = text.replace(" ", "").toUpperCase();
        if (!number.matches("RSI[0-9]{9}")) {
            throw new IllegalArgumentException(
                    "a number is RSI and 9 digits");
        }
        return number;
    }
}
