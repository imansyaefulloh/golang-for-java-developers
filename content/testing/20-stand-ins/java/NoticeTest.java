import static org.junit.jupiter.api.Assertions.*;

import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

class NoticeTest {
    final List<String> sent = new ArrayList<>();

    @Test
    void tells() {
        Tracker stub = number -> "delivered";
        Notice.tell(stub, sent::add, "RSI1");
        assertEquals(List.of("RSI1: delivered"), sent);
    }

    @Test
    void sendsNothingWithoutCourier() {
        Tracker stub = number -> {
            throw new IllegalStateException("down");
        };
        assertThrows(IllegalStateException.class,
                () -> Notice.tell(stub, sent::add, "RSI1"));
        assertEquals(List.of(), sent);
    }
}
