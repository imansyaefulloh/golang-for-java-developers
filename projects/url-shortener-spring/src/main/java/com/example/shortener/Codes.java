package com.example.shortener;

import java.security.SecureRandom;

final class Codes {
    private static final String LETTERS =
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";
    private static final SecureRandom RANDOM = new SecureRandom();

    private Codes() {}

    static String next() {
        var code = new StringBuilder();
        for (int i = 0; i < 7; i++) {
            code.append(LETTERS.charAt(RANDOM.nextInt(LETTERS.length())));
        }
        return code.toString();
    }
}
