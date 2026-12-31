package com.example.pigura;

import static org.assertj.core.api.Assertions.assertThat;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.http.HttpResponse.BodyHandlers;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.system.CapturedOutput;
import org.springframework.boot.test.system.OutputCaptureExtension;
import org.springframework.boot.test.web.server.LocalServerPort;

/** Uses a real server, because servlets and filters belong to it. */
@ExtendWith(OutputCaptureExtension.class)
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT)
class PagesTest {
    @LocalServerPort
    int port;

    HttpResponse<String> get(String path) throws Exception {
        try (var client = HttpClient.newHttpClient()) {
            // Like a browser, which prefers HTML.
            var request = HttpRequest.newBuilder(URI.create("http://localhost:" + port + path)).header("Accept", "text/html").build();
            return client.send(request, BodyHandlers.ofString());
        }
    }

    @ParameterizedTest
    @CsvSource({"/,200,<h1>Pigura</h1>", "/contact,200,Write to us", "/galleries/7,200,Gallery 7", "/galleries/0,404,''", "/galleries/cats,400,''", "/nope,404,''",
            "/gallery-pages/1,200,<li>Boats in the harbor</li>", "/gallery-pages/1,200,<li>Fish &amp; chips</li>", "/gallery-pages/2,200,There are no photos yet.", "/gallery-pages/3,404,''"})
    void answers(String path, int status, String part) throws Exception {
        var response = get(path);
        assertThat(response.statusCode()).isEqualTo(status);
        assertThat(response.body()).contains(part);
        assertThat(response.headers().firstValue("Content-Type").orElse("")).startsWith("text/html");
    }

    @Test
    void logHasTheStatus(CapturedOutput output) throws Exception {
        get("/galleries/7");
        get("/galleries/0");
        assertThat(output).contains("GET \"/galleries/7\" 200 ").contains("GET \"/galleries/0\" 404 ");
    }

    @Test
    void onlyGalleriesAreNotStored() throws Exception {
        assertThat(get("/galleries/7").headers().firstValue("Cache-Control")).contains("no-store");
        assertThat(get("/").headers().firstValue("Cache-Control")).isEmpty();
    }
}
