package com.example.shortener;

import java.util.Optional;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

@Repository
class JdbcLinkStore implements LinkStore {
    private final JdbcClient jdbc;

    JdbcLinkStore(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    // region add
    @Override
    public Optional<Link> add(String code, String url) {
        return jdbc.sql("""
                INSERT INTO links (code, url) VALUES (?, ?)
                ON CONFLICT (code) DO NOTHING
                RETURNING code, url, created_at, visits""")
            .params(code, url).query(Link.class).optional();
    }
    // endregion

    @Override
    public Optional<Link> get(String code) {
        return jdbc.sql("SELECT code, url, created_at, visits FROM links WHERE code = ?")
            .param(code).query(Link.class).optional();
    }

    @Override
    public Optional<Link> visit(String code) {
        return jdbc.sql("""
                UPDATE links SET visits = visits + 1 WHERE code = ?
                RETURNING code, url, created_at, visits""")
            .param(code).query(Link.class).optional();
    }
}
