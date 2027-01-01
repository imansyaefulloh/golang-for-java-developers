package com.example.shop;

import java.sql.Timestamp;
import java.util.List;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

@Repository
public class ShipmentStore {
    private final JdbcClient db;

    ShipmentStore(JdbcClient db) {
        this.db = db;
    }

    public void add(Shipment p) {
        db.sql("INSERT INTO parcels (number, name, status, created_at) VALUES (?, ?, ?, ?)")
                .params(p.number(), p.name(), p.status(), Timestamp.from(p.created()))
                .update();
    }

    /** Returns all shipments, the newest first. */
    public List<Shipment> all() {
        return db.sql("SELECT * FROM parcels ORDER BY created_at DESC, number")
                .query((row, i) -> new Shipment(row.getString("number"), row.getString("name"),
                        row.getString("status"), row.getTimestamp("created_at").toInstant()))
                .list();
    }
}
