import java.security.SecureRandom;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.Base64;
import java.util.Random;

public class Main {
    // weakToken depends only on the time.
    static long weakToken(long second) {
        return new Random(second).nextLong();
    }

    static String strongToken() {
        var bytes = new byte[16];
        new SecureRandom().nextBytes(bytes);
        return Base64.getUrlEncoder().withoutPadding()
                .encodeToString(bytes);
    }

    public static void main(String[] args) {
        var signedIn = Instant.parse("2026-05-04T09:30:12Z");
        long secret = weakToken(signedIn.getEpochSecond());

        // Somebody knows only the minute.
        long start = signedIn.truncatedTo(ChronoUnit.MINUTES)
                .getEpochSecond();
        for (int i = 0; i < 60; i++) {
            if (weakToken(start + i) == secret) {
                System.out.printf(
                        "weak token after %d guesses%n",
                        i + 1);
            }
        }

        var a = strongToken();
        var b = strongToken();
        System.out.println("strong tokens are equal: "
                + a.equals(b));
        System.out.println("at least 22 characters: "
                + (a.length() >= 22));
    }
}
