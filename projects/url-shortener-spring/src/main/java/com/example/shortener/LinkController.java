package com.example.shortener;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;
import java.net.URI;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
class LinkController {
    // region request
    record CreateRequest(
        @NotBlank @Size(max = 2048) @Pattern(regexp = "(?i)https?://[^/].*") String url) {}
    // endregion

    record CreateResponse(String code, String shortUrl, String url) {}

    private final LinkStore store;
    private final String baseUrl;

    LinkController(LinkStore store, @Value("${app.base-url}") String baseUrl) {
        this.store = store;
        this.baseUrl = baseUrl;
    }

    // region create
    @PostMapping("/api/links")
    ResponseEntity<CreateResponse> create(@Valid @RequestBody CreateRequest request) {
        for (int attempt = 0; attempt < 5; attempt++) {
            var link = store.add(Codes.next(), request.url());
            if (link.isPresent()) {
                var shortUrl = baseUrl + "/" + link.get().code();
                return ResponseEntity.created(URI.create(shortUrl))
                    .body(new CreateResponse(link.get().code(), shortUrl, request.url()));
            }
        }
        throw new IllegalStateException("no free code found");
    }
    // endregion

    @GetMapping("/api/links/{code}")
    Link show(@PathVariable String code) {
        return store.get(code).orElseThrow(LinkNotFoundException::new);
    }

    @GetMapping("/{code}")
    ResponseEntity<Void> follow(@PathVariable String code) {
        var link = store.visit(code).orElseThrow(LinkNotFoundException::new);
        return ResponseEntity.status(HttpStatus.FOUND).location(URI.create(link.url())).build();
    }
}
