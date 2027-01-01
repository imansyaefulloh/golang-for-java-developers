import java.security.MessageDigest;
import java.util.HexFormat;
import java.util.List;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

public class Main {
    // A real key is random, and isn't in the code.
    static final byte[] KEY =
            "only the server knows this".getBytes();

    static String signature(String value) throws Exception {
        var mac = Mac.getInstance("HmacSHA256");
        mac.init(new SecretKeySpec(KEY, "HmacSHA256"));
        var hash = mac.doFinal(value.getBytes());
        return HexFormat.of().formatHex(hash, 0, 8);
    }

    static String sign(String value) throws Exception {
        return value + "." + signature(value);
    }

    static boolean check(String signed) throws Exception {
        int i = signed.lastIndexOf('.');
        if (i < 0) {
            return false;
        }
        var want = signature(signed.substring(0, i));
        return MessageDigest.isEqual(want.getBytes(),
                signed.substring(i + 1).getBytes());
    }

    public static void main(String[] args) throws Exception {
        var cookie = sign("dewi");
        var changed = cookie.replace("dewi", "budi");
        for (var c : List.of(cookie, changed, "budi")) {
            System.out.printf("%-22s %b%n", c, check(c));
        }
    }
}
