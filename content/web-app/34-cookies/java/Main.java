import java.net.HttpCookie;
import java.util.List;
import java.util.Optional;

public class Main {
    // home gets the Cookie header, and returns Set-Cookie.
    static Optional<String> home(String header) {
        if (!header.startsWith("user=")) {
            System.out.println("server: I don't know you");
            return Optional.of("user=dewi; Max-Age=60");
        }
        var name = header.substring("user=".length());
        System.out.println("server: hello, " + name);
        return Optional.empty();
    }

    public static void main(String[] args) {
        System.out.println("first request");
        var header = home("").orElseThrow();
        System.out.println("Set-Cookie: " + header);

        var cookie = HttpCookie.parse(header).get(0);
        for (var value : List.of(cookie.getValue(), "budi")) {
            System.out.println("next request");
            var next = cookie.getName() + "=" + value;
            System.out.println("Cookie: " + next);
            home(next);
        }
    }
}
