package com.example.pigura;

import org.springframework.data.repository.Repository;
import org.springframework.stereotype.Component;

// region rules
interface GalleryOwners extends Repository<GalleryEntity, Long> {
    boolean existsByIdAndOwnerEmail(long id, String email);
}

@Component("galleryRules")
class GalleryRules {
    private final GalleryOwners owners;

    GalleryRules(GalleryOwners owners) {
        this.owners = owners;
    }

    public boolean isOwner(long id, String email) {
        return owners.existsByIdAndOwnerEmail(id, email);
    }
}
// endregion
