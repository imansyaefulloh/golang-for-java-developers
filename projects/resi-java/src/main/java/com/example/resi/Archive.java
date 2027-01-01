package com.example.resi;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardOpenOption;

/** Keeps the labels of sent parcels as files in a folder. */
final class Archive {
    private final Path folder;

    Archive(Path folder) {
        this.folder = folder;
    }

    /** Stores a label, and never replaces one. */
    void save(String number, String label) throws IOException {
        Files.writeString(file(number), label, StandardOpenOption.CREATE_NEW);
    }

    String load(String number) throws IOException {
        return Files.readString(file(number));
    }

    private Path file(String number) {
        return folder.resolve(number + ".txt");
    }
}
