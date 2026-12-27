import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class ShippingTest {
    @ParameterizedTest(name = "{0}")
    @CsvSource({
        "light, 120, 3",
        "just light, 500, 3",
        "medium, 501, 7",
        "heavy, 2500, 12",
    })
    void cost(String name, int grams, int want) {
        assertEquals(want, Shipping.cost(grams));
    }

    @Test
    void costWithoutWeight() {
        assertThrows(IllegalArgumentException.class,
                () -> Shipping.cost(0));
    }
}
