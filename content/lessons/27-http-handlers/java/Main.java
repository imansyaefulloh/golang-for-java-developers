import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.*;
import java.util.Map;

public class Main {
    static final Map<String, Integer> STOCK =
            Map.of("tea", 12, "rice", 3);

    /** Answers with the number of pieces in stock. */
    static void showStock(HttpExchange exchange)
            throws IOException {
        String path = exchange.getRequestURI().getPath();
        String product = path.substring("/stock/".length());
        Integer count = STOCK.get(product);
        if (count == null) {
            send(exchange, 404, "no such product\n");
            return;
        }
        send(exchange, 200, count + " in stock\n");
    }

    static void send(HttpExchange exchange, int status,
            String text) throws IOException {
        try (exchange) {
            byte[] body = text.getBytes();
            exchange.sendResponseHeaders(status, body.length);
            exchange.getResponseBody().write(body);
        }
    }

    /** Asks the server, and prints its answer. */
    static void get(String url) throws Exception {
        try (var client = HttpClient.newHttpClient()) {
            var request = HttpRequest.newBuilder()
                    .uri(URI.create(url)).build();
            var response = client.send(request,
                    HttpResponse.BodyHandlers.ofString());
            System.out.print(response.statusCode()
                    + ": " + response.body());
        }
    }

    public static void main(String[] args) throws Exception {
        var address = new InetSocketAddress("127.0.0.1", 0);
        var server = HttpServer.create(address, 0);
        server.createContext("/stock/", Main::showStock);
        server.start();

        String url = "http:/" + server.getAddress();
        get(url + "/stock/tea");
        get(url + "/stock/coffee");
        server.stop(0);
    }
}
