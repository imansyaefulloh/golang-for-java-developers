import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpRequest.BodyPublishers;
import java.net.http.HttpResponse.BodyHandlers;
import java.util.Objects;

public class Main {
    static void describe(HttpExchange exchange)
            throws IOException {
        try (exchange) {
            var uri = exchange.getRequestURI();
            var query = uri.getRawQuery(); // null without one
            var body = new String(
                    exchange.getRequestBody().readAllBytes());
            System.out.println(exchange.getRequestMethod()
                    + " " + uri.getPath());
            System.out.println("  query: "
                    + Objects.toString(query, ""));
            System.out.println("  agent: "
                    + exchange.getRequestHeaders()
                            .getFirst("user-agent"));
            System.out.println("  body:  " + body);
            exchange.sendResponseHeaders(200, -1);
        }
    }

    static void send(String method, String url, String body)
            throws Exception {
        try (var client = HttpClient.newHttpClient()) {
            var request = HttpRequest.newBuilder()
                    .uri(URI.create(url))
                    .header("User-Agent", "example")
                    .method(method,
                            BodyPublishers.ofString(body))
                    .build();
            client.send(request, BodyHandlers.discarding());
        }
    }

    public static void main(String[] args) throws Exception {
        var address = new InetSocketAddress("127.0.0.1", 0);
        var server = HttpServer.create(address, 0);
        server.createContext("/", Main::describe);
        server.start();
        String url = "http:/" + server.getAddress();
        send("GET", url + "/galleries?page=2&sort=title", "");
        send("GET", url + "/questions/caf%C3%A9", "");
        send("POST", url + "/contact",
                "name=Rani&text=Hello%21");
        server.stop(0);
    }
}
