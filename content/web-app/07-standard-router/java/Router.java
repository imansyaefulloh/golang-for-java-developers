import java.util.ArrayList;
import java.util.List;
import java.util.function.Function;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** The JDK's server only knows prefixes of paths. */
class Router {
    private record Route(String method, Pattern path,
            Function<Matcher, String> handler) {}

    private final List<Route> routes = new ArrayList<>();

    /** Earlier routes win. */
    void add(String method, String path,
            Function<Matcher, String> handler) {
        var pattern = Pattern.compile(path);
        routes.add(new Route(method, pattern, handler));
    }

    String answer(String method, String path) {
        boolean known = false;
        for (var route : routes) {
            var match = route.path().matcher(path);
            if (!match.matches()) {
                continue;
            }
            if (route.method().equals(method)) {
                return "200 " + route.handler().apply(match);
            }
            known = true;
        }
        return known ? "405" : "404";
    }
}
