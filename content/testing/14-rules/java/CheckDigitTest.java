import static org.junit.jupiter.api.Assertions.*;

import java.util.Random;
import org.junit.jupiter.api.Test;

class CheckDigitTest {
    /** Each digit typed wrong changes the check digit. */
    @Test
    void findsEveryTypo() {
        var random = new Random(1);
        for (int n = 0; n < 1000; n++) {
            String digits = "%08d".formatted(
                    random.nextInt(100_000_000));
            for (int i = 0; i < 8; i++) {
                for (char c = '0'; c <= '9'; c++) {
                    String typo = digits.substring(0, i)
                            + c + digits.substring(i + 1);
                    if (typo.equals(digits)) continue;
                    assertNotEquals(CheckDigit.of(digits),
                            CheckDigit.of(typo),
                            digits + " and " + typo);
                }
            }
        }
    }
}
