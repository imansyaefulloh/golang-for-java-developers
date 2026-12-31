package com.example.pigura;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.UUID;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

// region upload
@RestController
class UploadController {
    private final Path folder;

    UploadController(@Value("${photos.dir}") Path folder) {
        this.folder = folder;
    }

    @PostMapping("/account/photos")
    int upload(@RequestParam List<MultipartFile> photos) throws IOException {
        Files.createDirectories(folder);
        for (var photo : photos) {
            var name = UUID.randomUUID() + ".jpg"; // never photo.getOriginalFilename()
            photo.transferTo(folder.resolve(name).toAbsolutePath());
        }
        return photos.size();
    }
}
// endregion
