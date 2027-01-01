package com.example.shop;

import java.io.IOException;
import java.util.List;
import java.util.concurrent.TimeUnit;

/** Gives texts to a program that prints. */
public class Printer {
    private final List<String> command;

    public Printer(List<String> command) {
        this.command = command;
    }

    // region print
    public void print(String text) throws IOException, InterruptedException {
        var process = new ProcessBuilder(command).redirectErrorStream(true).start();
        try (var in = process.outputWriter()) {
            in.write(text);
        }
        if (!process.waitFor(10, TimeUnit.SECONDS)) {
            process.destroyForcibly();
            throw new IOException("the printer doesn't answer");
        }
        if (process.exitValue() != 0) {
            throw new IOException("print: " + new String(process.getInputStream().readAllBytes()).strip());
        }
    }
    // endregion
}
