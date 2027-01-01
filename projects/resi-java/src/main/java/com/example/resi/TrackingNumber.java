package com.example.resi;

import java.util.Locale;

/** A checked tracking number, such as RSI123456782. */
public record TrackingNumber(String value) {
    private static final String PREFIX = "RSI";

    /** Removes spaces, accepts lowercase letters, and checks the number. */
    public static TrackingNumber parse(String text) {
        // Without this check, "ſ" and "ı" would become S and I.
        if (!text.chars().allMatch(c -> c < 128)) {
            throw new IllegalArgumentException("a number has only letters from A to Z");
        }
        String number = text.replace(" ", "").toUpperCase(Locale.ROOT);
        if (!number.startsWith(PREFIX)) {
            throw new IllegalArgumentException("a tracking number starts with RSI");
        }
        String digits = number.substring(PREFIX.length());
        if (!digits.matches("[0-9]{9}")) {
            throw new IllegalArgumentException("a tracking number has 9 digits after RSI");
        }
        if (digits.charAt(8) != checkDigit(digits.substring(0, 8))) {
            throw new IllegalArgumentException("the check digit is wrong");
        }
        return new TrackingNumber(number);
    }

    /** Calculates the last digit from the others. Visible only in this package. */
    static char checkDigit(String digits) {
        int sum = 0;
        for (int i = 0; i < digits.length(); i++) {
            int digit = digits.charAt(digits.length() - 1 - i) - '0';
            if (i % 2 == 0) {
                digit *= 2;
                if (digit > 9) digit -= 9;
            }
            sum += digit;
        }
        return (char) ('0' + (10 - sum % 10) % 10);
    }
}
