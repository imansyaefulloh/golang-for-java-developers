import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class ParcelTest {
    @ParameterizedTest(name = "{0}")
    @CsvSource({
        "already clean, RSI123456782",
        "spaces, RSI 1234 5678 2",
        "spaces around it, ' RSI123456782 '",
        "lowercase letters, rsi123456782",
    })
    void parses(String name, String text) {
        assertEquals("RSI123456782", Parcel.parse(text));
    }

    @ParameterizedTest(name = "{0}")
    @CsvSource({
        "empty, ''",
        "wrong start, ABC123456782",
        "too short, RSI1234",
        "a letter, RSI1234x6782",
    })
    void refuses(String name, String text) {
        assertThrows(IllegalArgumentException.class,
                () -> Parcel.parse(text));
    }
}
