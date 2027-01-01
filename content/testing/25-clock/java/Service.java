import java.time.Clock;
import java.time.LocalTime;

/** Doesn't disturb customers at night. */
record Service(Clock clock) {
    boolean maySend() {
        int hour = LocalTime.now(clock).getHour();
        return hour >= 7 && hour < 21;
    }
}
