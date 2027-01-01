package com.example.pigura;

/** Has a message that visitors may read. */
class PublicException extends RuntimeException {
    PublicException(String message) {
        super(message);
    }
}
