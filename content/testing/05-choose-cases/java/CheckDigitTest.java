import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class CheckDigitTest {
    @ParameterizedTest(name = "{0}")
    @CsvSource({
        "zeros, 00000000, 0",
        "only the last digit, 00000001, 8",
        "a double above 9, 00000005, 9",
        "only the digit before, 00000010, 9",
        "all positions, 12345678, 2",
        "a sum that ends in 0, 31415926, 0",
    })
    void of(String name, String digits, char want) {
        assertEquals(want, CheckDigit.of(digits));
    }
}
