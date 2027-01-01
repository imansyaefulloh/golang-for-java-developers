package com.example.resi;

import static com.github.tomakehurst.wiremock.client.WireMock.equalTo;
import static com.github.tomakehurst.wiremock.client.WireMock.get;
import static com.github.tomakehurst.wiremock.client.WireMock.getRequestedFor;
import static com.github.tomakehurst.wiremock.client.WireMock.notFound;
import static com.github.tomakehurst.wiremock.client.WireMock.okJson;
import static com.github.tomakehurst.wiremock.client.WireMock.urlEqualTo;
import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import com.github.tomakehurst.wiremock.junit5.WireMockRuntimeInfo;
import com.github.tomakehurst.wiremock.junit5.WireMockTest;
import java.io.IOException;
import org.junit.jupiter.api.Test;

// region server
@WireMockTest
class CourierClientTest {
    @Test
    void tracks(WireMockRuntimeInfo server) throws Exception {
        var courier = server.getWireMock();
        courier.register(get("/v1/parcels/RSI123456782")
                .willReturn(okJson("{\"status\": \"delivered\"}")));

        var client = new CourierClient(server.getHttpBaseUrl(), "test-key");

        assertThat(client.track("RSI123456782")).contains("delivered");
        courier.verifyThat(getRequestedFor(urlEqualTo("/v1/parcels/RSI123456782"))
                .withHeader("Authorization", equalTo("Bearer test-key")));
    }
    // endregion

    @Test
    void refusesUnknownNumbers(WireMockRuntimeInfo server) {
        server.getWireMock().register(get("/v1/parcels/RSI999999998").willReturn(notFound()));
        var client = new CourierClient(server.getHttpBaseUrl(), "test-key");

        assertThatThrownBy(() -> client.track("RSI999999998"))
                .isInstanceOf(IOException.class)
                .hasMessageContaining("404");
    }
}
