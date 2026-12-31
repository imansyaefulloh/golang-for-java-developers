import java.security.MessageDigest;
import java.util.HexFormat;
import java.util.List;
import javax.crypto.SecretKeyFactory;
import javax.crypto.spec.PBEKeySpec;

public class Main {
    record User(String name, String password, String salt) {}

    static byte[] sha256(String text) throws Exception {
        return MessageDigest.getInstance("SHA-256")
                .digest(text.getBytes());
    }

    // slow does the same work 200,000 times.
    static String slow(String password, String salt)
            throws Exception {
        var spec = new PBEKeySpec(password.toCharArray(),
                salt.getBytes(), 200_000, 64);
        var name = "PBKDF2WithHmacSHA256";
        var hash = SecretKeyFactory.getInstance(name)
                .generateSecret(spec).getEncoded();
        return HexFormat.of().formatHex(hash);
    }

    public static void main(String[] args) throws Exception {
        var users = List.of(
                new User("dewi", "sunshine", "k3X9"),
                new User("budi", "sunshine", "p7Qa"),
                new User("citra", "Sunshine", "m2Zt"));
        System.out.println("SHA-256, the start of it");
        for (var u : users) {
            var hash = HexFormat.of()
                    .formatHex(sha256(u.password()), 0, 8);
            System.out.printf("%-6s%s%n", u.name(), hash);
        }
        System.out.println("Slow, with a salt");
        for (var u : users) {
            var hash = slow(u.password(), u.salt());
            System.out.printf("%-6s%s%n", u.name(), hash);
        }

        System.out.println("Guessing the first hash");
        var stolen = sha256(users.get(0).password());
        for (var guess : List.of("123456", "sunshine")) {
            var hash = sha256(guess);
            if (MessageDigest.isEqual(hash, stolen)) {
                System.out.println(
                        "the password is " + guess);
            }
        }
    }
}
