package com.example.pigura;

import jakarta.persistence.Entity;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;

// region relation
@Entity
@Table(name = "galleries")
class GalleryEntity {
    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    private String title;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "user_id")
    private UserEntity owner;
    // endregion

    protected GalleryEntity() {}

    GalleryEntity(String title, UserEntity owner) {
        this.title = title;
        this.owner = owner;
    }

    Long getId() {
        return id;
    }

    String getTitle() {
        return title;
    }

    UserEntity getOwner() {
        return owner;
    }
}
