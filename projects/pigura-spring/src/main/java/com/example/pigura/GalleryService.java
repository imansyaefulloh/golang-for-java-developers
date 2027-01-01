package com.example.pigura;

import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.stereotype.Service;

// region service
@Service
class GalleryService {
    private final GalleryRepository galleries;

    GalleryService(GalleryRepository galleries) {
        this.galleries = galleries;
    }

    @PreAuthorize("@galleryRules.isOwner(#id, authentication.name)")
    public void delete(long id) {
        galleries.deleteById(id);
    }
}
// endregion
