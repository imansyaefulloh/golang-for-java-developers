package com.example.resi;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import java.io.IOException;
import java.nio.file.FileAlreadyExistsException;
import java.nio.file.Path;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

// region folder
class ArchiveTest {
    @TempDir
    Path folder;

    Archive archive;

    @BeforeEach
    void openArchive() {
        archive = new Archive(folder);
    }

    @Test
    void keepsTheFirstLabel() throws IOException {
        archive.save("RSI123456782", "first");

        assertThatThrownBy(() -> archive.save("RSI123456782", "second"))
                .isInstanceOf(FileAlreadyExistsException.class);
        assertThat(archive.load("RSI123456782")).isEqualTo("first");
    }
}
// endregion
