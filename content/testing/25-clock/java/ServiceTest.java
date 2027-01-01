import static org.junit.jupiter.api.Assertions.*;

import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class ServiceTest {
    @ParameterizedTest
    @CsvSource({
        "06:59, false", "07:00, true",
        "20:59, true", "21:00, false"
    })
    void maySend(String time, boolean want) {
        var now = Instant.parse(
                "2027-01-01T" + time + ":00Z");
        var clock = Clock.fixed(now, ZoneOffset.UTC);
        assertEquals(want, new Service(clock).maySend());
    }
}
