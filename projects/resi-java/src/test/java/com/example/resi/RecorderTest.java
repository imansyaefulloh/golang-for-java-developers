package com.example.resi;

import static com.github.tomakehurst.wiremock.client.WireMock.get;
import static com.github.tomakehurst.wiremock.client.WireMock.okJson;
import static com.github.tomakehurst.wiremock.core.WireMockConfiguration.options;
import static org.assertj.core.api.Assertions.assertThat;

import com.github.tomakehurst.wiremock.WireMockServer;
import java.nio.file.Files;
import java.nio.file.Path;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class RecorderTest {
    @TempDir
    Path folder;

    // region record
    /** Sends a request to the real courier, and saves its answer in the folder "mappings". */
    void record(String courier, Path folder) throws Exception {
        Files.createDirectories(folder.resolve("mappings"));
        var recorder = new WireMockServer(options().dynamicPort().withRootDirectory(folder.toString()));
        recorder.start();
        try {
            recorder.startRecording(courier);
            new CourierClient(recorder.baseUrl(), "test-key").track("RSI409173267");
            recorder.stopRecording();
        } finally {
            recorder.stop();
        }
    }
    // endregion

    @Test
    void savesTheAnswer() throws Exception {
        var courier = new WireMockServer(options().dynamicPort());
        courier.start();
        try {
            courier.stubFor(get("/v1/parcels/RSI409173267").willReturn(okJson("{\"status\": \"on the way\"}")));
            record(courier.baseUrl(), folder);
        } finally {
            courier.stop();
        }
        try (var files = Files.list(folder.resolve("mappings"))) {
            assertThat(files.toList()).singleElement()
                    .satisfies(file -> assertThat(Files.readString(file)).contains("RSI409173267", "on the way"));
        }
    }
}
