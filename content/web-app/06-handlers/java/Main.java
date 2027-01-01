import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpHandler;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse.BodyHandlers;

public class Main {
    record Page(String text) implements HttpHandler {
        public void handle(HttpExchange e)
                throws IOException {
            answer(e, text);
        }
    }

    static void hello(HttpExchange e) throws IOException {
        var path = e.getRequestURI().getPath();
        answer(e, "Hello from " + path);
    }

    /** Wraps a handler in another one. */
    static HttpHandler logged(HttpHandler next) {
        return e -> {
            System.out.println("log: " + e.getRequestMethod()
                    + " " + e.getRequestURI().getPath());
            next.handle(e);
        };
    }

    static void answer(HttpExchange e, String text)
            throws IOException {
        try (e) {
            e.sendResponseHeaders(200, text.length());
            e.getResponseBody().write(text.getBytes());
        }
    }

    static void show(HttpHandler handler) throws Exception {
        var address = new InetSocketAddress("127.0.0.1", 0);
        var server = HttpServer.create(address, 0);
        server.createContext("/", handler);
        server.start();
        try (var client = HttpClient.newHttpClient()) {
            var uri = URI.create(
                    "http:/" + server.getAddress() + "/test");
            System.out.println(client.send(
                    HttpRequest.newBuilder(uri).build(),
                    BodyHandlers.ofString()).body());
        }
        server.stop(0);
    }

    public static void main(String[] args) throws Exception {
        show(new Page("Write to us"));
        show(Main::hello);
        show(logged(new Page("Write to us")));
    }
}
