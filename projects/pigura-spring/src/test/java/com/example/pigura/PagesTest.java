package com.example.pigura;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.Mockito.timeout;
import static org.mockito.Mockito.verify;

import java.net.CookieManager;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.http.HttpResponse.BodyHandlers;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.UUID;
import java.util.regex.Pattern;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.api.io.TempDir;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.mockito.ArgumentCaptor;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.system.CapturedOutput;
import org.springframework.boot.test.system.OutputCaptureExtension;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.mail.SimpleMailMessage;
import org.springframework.mail.javamail.JavaMailSender;
import org.springframework.mock.web.MockMultipartFile;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.authentication.TestingAuthenticationToken;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.test.context.bean.override.mockito.MockitoBean;

/** Uses a real server, because servlets and filters belong to it. */
@ExtendWith(OutputCaptureExtension.class)
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT)
class PagesTest {
    @Autowired
    UserStore users;

    @Autowired
    UserRepository accounts;

    @Autowired
    JdbcUsers jdbcUsers;

    @Autowired
    JdbcClient db;

    @Autowired
    GalleryRepository galleries;

    @Autowired
    GalleryService galleryService;

    @Autowired
    ResetMailer mailer;

    @Autowired
    ErrorPages errorPages;

    @MockitoBean
    JavaMailSender mail;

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
            "/gallery-pages/1,200,<li>Boats in the harbor</li>", "/gallery-pages/1,200,<li>Fish &amp; chips</li>", "/gallery-pages/2,200,There are no photos yet.", "/gallery-pages/3,404,''",
            "/questions,200,<title>Questions · Pigura</title>", "/questions,200,Is Pigura free?", "/sign-up,200,Email address"})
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

    /** Opens the page with a form first, as a browser does, because the form contains a secret. */
    HttpResponse<String> submit(HttpClient client, String path, String form) throws Exception {
        var uri = URI.create("http://localhost:" + port + path);
        var page = client.send(HttpRequest.newBuilder(uri).header("Accept", "text/html").build(), BodyHandlers.ofString()).body();
        var token = Pattern.compile("name=\"_csrf\"[^>]* value=\"([^\"]+)\"").matcher(page);
        assertThat(token.find()).isTrue();
        return post(client, path, form + "&_csrf=" + token.group(1));
    }

    HttpResponse<String> post(HttpClient client, String path, String form) throws Exception {
        var request = HttpRequest.newBuilder(URI.create("http://localhost:" + port + path))
                .header("Accept", "text/html")
                .header("Content-Type", "application/x-www-form-urlencoded")
                .POST(HttpRequest.BodyPublishers.ofString(form))
                .build();
        return client.send(request, BodyHandlers.ofString());
    }

    HttpClient browser() {
        return HttpClient.newBuilder().cookieHandler(new CookieManager()).build();
    }

    HttpResponse<String> signUp(String form) throws Exception {
        return submit(browser(), "/sign-up", form);
    }

    @Test
    void refusesFormsWithoutTheSecret() throws Exception {
        assertThat(post(browser(), "/sign-up", "email=dewi@mail.example&password=correct+horse").statusCode()).isEqualTo(403);
    }

    @Test
    void readsUsersWithJdbcAndJpa() {
        var email = UUID.randomUUID() + "@mail.example";
        accounts.save(new UserEntity(email, "hash"));
        assertThat(jdbcUsers.byEmail(email)).get().extracting(User::email).isEqualTo(email);
        assertThat(jdbcUsers.byEmail("nobody")).isEmpty();
        assertThat(jdbcUsers.all().getFirst().email()).isEqualTo(email);
        assertThat(accounts.findByEmail(email)).get().extracting(UserEntity::getPasswordHash).isEqualTo("hash");
    }

    @Test
    void signsInWithAHashFromGoAndKeepsTheSessionInTheDatabase() throws Exception {
        var email = UUID.randomUUID() + "@mail.example";
        accounts.save(new UserEntity(email, "$2a$10$0GRuiq/BlhrM3gGCSqahAeFfck5KAmw.WrH6KDochRdkIeSrBe2Fa"));
        var client = browser();
        assertThat(submit(client, "/login", "username=" + email + "&password=wrong").headers().firstValue("Location").orElse("")).endsWith("/login?error");
        assertThat(submit(client, "/login", "username=" + email + "&password=correct+horse").headers().firstValue("Location").orElse("")).endsWith("/");
        assertThat(client.send(HttpRequest.newBuilder(URI.create("http://localhost:" + port + "/account")).build(), BodyHandlers.ofString()).body()).isEqualTo("You are signed in as " + email);
        assertThat(db.sql("SELECT count(*) FROM spring_session WHERE principal_name = ?").param(email).query(Integer.class).single()).isEqualTo(1);
    }

    @Test
    void signUpChecksTheForm() throws Exception {
        int before = users.count();
        assertThat(signUp("email=dewi&password=secret").body()).contains("must be a well-formed email address", "size must be between 8 and 72");
        assertThat(users.count()).isEqualTo(before);

        var response = signUp("email=dewi@mail.example&password=correct+horse");
        assertThat(response.statusCode()).isEqualTo(302);
        assertThat(response.headers().firstValue("Location").orElse("")).endsWith("/signed-up");
        assertThat(users.count()).isEqualTo(before + 1);
    }

    @Test
    void onlyGalleriesAreNotStored() throws Exception {
        assertThat(get("/galleries/7").headers().firstValue("Cache-Control")).contains("no-store");
        assertThat(get("/").headers().firstValue("Cache-Control")).isEmpty();
    }

    @Test
    void sendsStrangersToTheForm() throws Exception {
        assertThat(get("/account").headers().firstValue("Location").orElse("")).endsWith("/login");
    }

    @Test
    void readsGalleriesWithTheirOwner() {
        var email = UUID.randomUUID() + "@mail.example";
        var owner = accounts.save(new UserEntity(email, "hash"));
        galleries.save(new GalleryEntity(email, owner));
        // The owner is loaded, although the transaction has ended.
        assertThat(galleries.withOwner(email)).singleElement().extracting(g -> g.getOwner().getEmail()).isEqualTo(email);
        accounts.delete(owner);
        assertThat(galleries.withOwner(email)).isEmpty();
    }

    @Test
    void sendsEmailsInTheBackground() {
        mailer.send("dewi@mail.example", "https://pigura.example/reset-password?token=x");
        var sent = ArgumentCaptor.forClass(SimpleMailMessage.class);
        verify(mail, timeout(5000)).send(sent.capture());
        assertThat(sent.getValue().getTo()).containsExactly("dewi@mail.example");
        assertThat(sent.getValue().getText()).contains("token=x");
    }

    @Test
    void decidesWhatVisitorsRead(CapturedOutput output) {
        assertThat(errorPages.forVisitors(new PublicException("This address is taken."))).isEqualTo("This address is taken.");
        assertThat(errorPages.onlyForTheLog(new DataAccessResourceFailureException("no connection to 10.0.0.7"))).isEqualTo("Something went wrong.");
        assertThat(output).contains("10.0.0.7");
    }

    @Test
    void onlyTheOwnerDeletesAGallery() {
        var email = UUID.randomUUID() + "@mail.example";
        var gallery = galleries.save(new GalleryEntity("Sea", accounts.save(new UserEntity(email, "hash"))));
        try {
            as("budi@mail.example");
            assertThatThrownBy(() -> galleryService.delete(gallery.getId())).isInstanceOf(AccessDeniedException.class);
            assertThat(galleries.existsById(gallery.getId())).isTrue();
            as(email);
            galleryService.delete(gallery.getId());
            assertThat(galleries.existsById(gallery.getId())).isFalse();
        } finally {
            SecurityContextHolder.clearContext();
        }
    }

    private static void as(String email) {
        SecurityContextHolder.getContext().setAuthentication(new TestingAuthenticationToken(email, null, "USER"));
    }

    @Test
    void storesUploadsUnderNewNames(@TempDir Path folder) throws Exception {
        var photo = new MockMultipartFile("photos", "../../boat.jpg", "image/jpeg", "a photo".getBytes());
        assertThat(new UploadController(folder).upload(List.of(photo))).isEqualTo(1);
        try (var files = Files.list(folder)) {
            assertThat(files).singleElement().satisfies(file -> {
                assertThat(file).hasContent("a photo");
                assertThat(file.getFileName().toString()).doesNotContain("boat");
            });
        }
    }
}
