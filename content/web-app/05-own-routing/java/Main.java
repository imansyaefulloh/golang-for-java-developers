import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse.BodyHandlers;
import java.util.List;

public class Main {
    static void route(HttpExchange e) throws IOException {
        switch (e.getRequestURI().getPath()) {
            case "/" -> answer(e, 200, "Pigura");
            case "/contact" -> answer(e, 200, "Write to us");
            default -> answer(e, 404, "Page not found");
        }
    }

    static void answer(HttpExchange e, int status,
            String text) throws IOException {
        try (e) {
            byte[] body = text.getBytes();
            e.sendResponseHeaders(status, body.length);
            e.getResponseBody().write(body);
        }
    }

    public static void main(String[] args) throws Exception {
        var address = new InetSocketAddress("127.0.0.1", 0);
        var server = HttpServer.create(address, 0);
        server.createContext("/", Main::route);
        server.start();
        var paths = List.of(
                "/", "/contact", "/contact?from=home",
                "/Contact", "/contact/", "/nope");
        try (var client = HttpClient.newHttpClient()) {
            for (String path : paths) {
                var uri = URI.create(
                        "http:/" + server.getAddress()
                                + path);
                var response = client.send(
                        HttpRequest.newBuilder(uri).build(),
                        BodyHandlers.ofString());
                System.out.printf("%-19s %d %s%n", path,
                        response.statusCode(),
                        response.body());
            }
        }
        server.stop(0);
    }
}
