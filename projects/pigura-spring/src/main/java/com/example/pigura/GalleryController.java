package com.example.pigura;

import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.server.ResponseStatusException;

// region gallery
@RestController
@RequestMapping("/galleries")
class GalleryController {
    @GetMapping("/{id}")
    String show(@PathVariable long id) {
        if (id < 1) {
            throw new ResponseStatusException(HttpStatus.NOT_FOUND);
        }
        return "<h1>Gallery %d</h1><p>There are no photos yet.</p>".formatted(id);
    }
}
// endregion
