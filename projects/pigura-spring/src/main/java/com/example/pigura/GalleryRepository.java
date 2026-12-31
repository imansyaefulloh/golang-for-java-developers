package com.example.pigura;

import java.util.List;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;

// region join
interface GalleryRepository extends JpaRepository<GalleryEntity, Long> {
    @Query("SELECT g FROM GalleryEntity g JOIN FETCH g.owner WHERE g.title = :title")
    List<GalleryEntity> withOwner(String title);
}
// endregion
