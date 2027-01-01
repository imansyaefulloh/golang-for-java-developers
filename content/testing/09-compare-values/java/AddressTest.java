import static org.junit.jupiter.api.Assertions.*;

import java.util.List;
import org.junit.jupiter.api.Test;

class AddressTest {
    @Test
    void reads() {
        var want = new Address("Sari Dewi",
                List.of("Bandung"));
        assertEquals(want,
                Address.read("Sari Dewi\n\n Bandung \n"));
    }

    @Test
    void refusesAnIncompleteAddress() {
        assertThrows(Address.Incomplete.class,
                () -> Address.read("Sari Dewi"));
    }
}
