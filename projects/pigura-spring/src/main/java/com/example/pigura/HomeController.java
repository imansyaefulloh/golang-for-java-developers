package com.example.pigura;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

// region home
@RestController
class HomeController {
    @GetMapping("/")
    String home() {
        return "<h1>Pigura</h1><p>A home for your photos.</p>";
    }
}
// endregion
