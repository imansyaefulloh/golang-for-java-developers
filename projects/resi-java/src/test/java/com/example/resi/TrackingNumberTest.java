package com.example.resi;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class TrackingNumberTest {
    // region messages
    @Test
    void parsesSpacesAndLowercaseLetters() {
        var number = TrackingNumber.parse("rsi 1234 5678 2");

        assertThat(number.value())
                .as("the value of a number with spaces")
                .isEqualTo("RSI123456782");
    }
    // endregion

    // region package
    @Test
    void calculatesTheCheckDigit() {
        // Possible because this test is in the package of TrackingNumber.
        assertThat(TrackingNumber.checkDigit("12345678")).isEqualTo('2');
        assertThat(TrackingNumber.checkDigit("00000000")).isEqualTo('0');
    }
    // endregion

    @ParameterizedTest
    @ValueSource(strings = {"", "123456782", "RSI12345678", "RSI1234567820", "RSIx23456783", "RSI123456783", "RſI123456782", "RSı123456782"})
    void refuses(String text) {
        assertThatThrownBy(() -> TrackingNumber.parse(text)).isInstanceOf(IllegalArgumentException.class);
    }
}
