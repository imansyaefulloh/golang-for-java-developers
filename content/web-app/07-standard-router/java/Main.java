import java.util.List;

public class Main {
    public static void main(String[] args) {
        var router = new Router();
        router.add("GET", "/", m -> "Pigura");
        router.add("GET", "/contact", m -> "Write to us");
        router.add("GET", "/galleries/new", m -> "New one");
        router.add("GET", "/galleries/([^/]+)",
                m -> "Gallery " + m.group(1));

        for (var request : List.of(
                "GET /",
                "GET /contact",
                "POST /contact",
                "GET /galleries/7",
                "GET /galleries/new",
                "GET /galleries/7/photos")) {
            var parts = request.split(" ");
            System.out.println(request + ": "
                    + router.answer(parts[0], parts[1]));
        }
    }
}
