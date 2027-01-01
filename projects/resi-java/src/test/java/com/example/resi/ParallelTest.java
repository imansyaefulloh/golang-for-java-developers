package com.example.resi;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Tag;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.parallel.Execution;
import org.junit.jupiter.api.parallel.ExecutionMode;
import org.junit.jupiter.api.parallel.ResourceLock;
import org.junit.jupiter.api.parallel.Resources;

// region parallel
@Execution(ExecutionMode.CONCURRENT)
class ParallelTest {
    @Test
    void runsNextToOthers() {
        assertThat(TrackingNumber.parse("rsi 1234 5678 2").value()).isEqualTo("RSI123456782");
    }

    @Test
    @ResourceLock(Resources.SYSTEM_PROPERTIES)
    void changesSomethingGlobal() {
        System.setProperty("courier.url", "https://courier.example");
        assertThat(System.getProperty("courier.url")).endsWith(".example");
        System.clearProperty("courier.url");
    }
}
// endregion

class SlowTest {
    // region slow
    @Test
    @Tag("slow")
    void everyNumberHasOneCheckDigit() {
        for (int n = 0; n < 20_000; n++) {
            int right = 0;
            for (int digit = 0; digit < 10; digit++) {
                if (isValid("RSI%08d%d".formatted(n, digit))) right++;
            }
            assertThat(right).isEqualTo(1);
        }
    }
    // endregion

    private static boolean isValid(String number) {
        try {
            TrackingNumber.parse(number);
            return true;
        } catch (IllegalArgumentException e) {
            return false;
        }
    }
}
