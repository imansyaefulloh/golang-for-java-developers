package com.example.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import java.time.Instant;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.jdbc.test.autoconfigure.JdbcTest;
import org.springframework.boot.testcontainers.service.connection.ServiceConnection;
import org.springframework.context.annotation.Import;
import org.springframework.dao.DuplicateKeyException;
import org.testcontainers.junit.jupiter.Container;
import org.testcontainers.junit.jupiter.Testcontainers;
import org.testcontainers.postgresql.PostgreSQLContainer;

// region store
@JdbcTest
@Testcontainers
@Import(ShipmentStore.class)
class ShipmentStoreTest {
    @Container
    @ServiceConnection
    static PostgreSQLContainer db = new PostgreSQLContainer("postgres:18-alpine");

    @Autowired
    ShipmentStore store;

    @Test
    void sortsTheNewestFirst() {
        var old = new Shipment("RSI123456782", "Sari", "announced", Instant.parse("2027-01-04T02:00:00Z"));
        var young = new Shipment("RSI409173267", "Budi", "announced", Instant.parse("2027-01-05T02:00:00Z"));
        store.add(old);
        store.add(young);
        assertThat(store.all()).containsExactly(young, old);
    }
    // endregion

    @Test
    void hasEachNumberOnce() {
        var p = new Shipment("RSI123456782", "Sari", "announced", Instant.parse("2027-01-04T02:00:00Z"));
        store.add(p);
        assertThatThrownBy(() -> store.add(p)).isInstanceOf(DuplicateKeyException.class);
    }
}
