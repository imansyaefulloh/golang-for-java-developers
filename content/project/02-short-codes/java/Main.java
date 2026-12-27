import java.security.SecureRandom;
import java.util.HashSet;

public class Main {
    private static final String LETTERS =
        "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";
    private static final int CODE_LENGTH = 7;
    private static final SecureRandom RANDOM = new SecureRandom();

    /** Returns a random code, such as k3X9aQz. */
    static String newCode() {
        var code = new StringBuilder();
        for (int i = 0; i < CODE_LENGTH; i++) {
            code.append(LETTERS.charAt(RANDOM.nextInt(LETTERS.length())));
        }
        return code.toString();
    }

    public static void main(String[] args) {
        var seen = new HashSet<String>();
        for (int i = 0; i < 1000; i++) {
            seen.add(newCode());
        }
        System.out.println("Length: " + newCode().length());
        System.out.println("Different codes: " + seen.size() + " of 1000");
    }
}
