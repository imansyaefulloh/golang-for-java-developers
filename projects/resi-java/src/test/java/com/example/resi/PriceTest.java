package com.example.resi;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

// region limits
class PriceTest {
    @ParameterizedTest(name = "{0} g cost {1}")
    @CsvSource({"1, 5", "999, 5", "1000, 5", "1001, 10", "2000, 10"})
    void chargesForEachStartedKilogram(int grams, int want) {
        assertThat(Price.of(grams)).isEqualTo(want);
    }
}
// endregion
