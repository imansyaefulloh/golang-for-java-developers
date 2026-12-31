package com.example.pigura;

import static org.assertj.core.api.Assertions.assertThat;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse.BodyHandlers;
import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.test.context.ActiveProfiles;

/** Goes only as far as the way to GitHub, and never asks GitHub itself. */
@ActiveProfiles("github")
@SpringBootTest(
        webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
        properties = {"GITHUB_CLIENT_ID=id-1", "GITHUB_CLIENT_SECRET=secret-1"})
class GitHubLoginTest {
    @LocalServerPort
    int port;

    @Test
    void sendsVisitorsToGitHub() throws Exception {
        try (var client = HttpClient.newHttpClient()) {
            var request = HttpRequest.newBuilder(URI.create("http://localhost:" + port + "/oauth2/authorization/github")).build();
            var response = client.send(request, BodyHandlers.ofString());
            assertThat(response.statusCode()).isEqualTo(302);
            assertThat(response.headers().firstValue("Location").orElseThrow())
                    .startsWith("https://github.com/login/oauth/authorize?")
                    .contains("client_id=id-1", "state=", "code_challenge_method=S256")
                    .doesNotContain("secret-1");
        }
    }
}
