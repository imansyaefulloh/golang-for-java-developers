import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;

class ParcelTest {
    @Test
    void acceptsACorrectNumber() {
        assertTrue(Parcel.valid("RSI123456782"),
                "a correct number should be valid");
    }

    @Test
    void refusesOthers() {
        assertFalse(Parcel.valid("ABC123456782"),
                "a number needs RSI at the start");
        assertFalse(Parcel.valid("RSI1234"),
                "a number needs nine digits");
        assertFalse(Parcel.valid("RSI12345678x"),
                "a letter isn't a digit");
    }
}
