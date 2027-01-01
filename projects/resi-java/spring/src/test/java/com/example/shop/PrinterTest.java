package com.example.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class PrinterTest {
    @TempDir
    Path folder;

    /** Plays the printer in a process of its own. */
    static class FakePrinter {
        public static void main(String[] args) throws IOException {
            if (args.length == 0) {
                System.err.println("there is no paper");
                System.exit(1);
            }
            Files.write(Path.of(args[0]), System.in.readAllBytes());
        }
    }

    private static List<String> java(String... args) {
        var java = Path.of(System.getProperty("java.home"), "bin", "java").toString();
        var command = new java.util.ArrayList<>(List.of(java, "-cp", System.getProperty("java.class.path"), FakePrinter.class.getName()));
        command.addAll(List.of(args));
        return command;
    }

    @Test
    void printsTheText() throws Exception {
        var paper = folder.resolve("paper.txt");
        new Printer(java(paper.toString())).print("RSI123456782");
        assertThat(paper).hasContent("RSI123456782");
    }

    @Test
    void saysWhatThePrinterSaid() {
        assertThatThrownBy(() -> new Printer(java()).print("RSI123456782")).hasMessageContaining("there is no paper");
    }
}
