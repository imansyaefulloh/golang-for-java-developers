package com.example.pigura;

import java.util.List;
import java.util.Map;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.server.ResponseStatusException;

/** Has a path of its own, because GalleryController already answers at /galleries. */
@Controller
@RequestMapping("/gallery-pages")
class GalleryPageController {
    // region page
    record Gallery(String title, List<String> photos) {}

    private final Map<Long, Gallery> examples = Map.of(
            1L, new Gallery("A day at the sea", List.of("Boats in the harbor", "Fish & chips")),
            2L, new Gallery("Birthday", List.of()));

    @GetMapping("/{id}")
    String show(@PathVariable long id, Model model) {
        var gallery = examples.get(id);
        if (gallery == null) {
            throw new ResponseStatusException(HttpStatus.NOT_FOUND);
        }
        model.addAttribute("gallery", gallery);
        return "gallery"; // templates/gallery.html
    }
    // endregion
}
