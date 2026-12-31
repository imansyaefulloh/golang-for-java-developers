package com.example.pigura;

import java.util.List;
import java.util.Optional;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

// region jdbc
@Repository
class JdbcUsers {
    private final JdbcClient db;

    JdbcUsers(JdbcClient db) {
        this.db = db;
    }

    Optional<User> byEmail(String email) {
        return db.sql("SELECT id, email, created_at FROM users WHERE email = ?")
                .param(email)
                .query(User.class)
                .optional();
    }

    List<User> all() {
        return db.sql("SELECT id, email, created_at FROM users ORDER BY id DESC")
                .query(User.class)
                .list();
    }
}
// endregion
