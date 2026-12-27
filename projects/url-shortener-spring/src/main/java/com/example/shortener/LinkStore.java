package com.example.shortener;

import java.util.Optional;

// region store
interface LinkStore {
    /** Returns nothing if the code is already taken. */
    Optional<Link> add(String code, String url);

    Optional<Link> get(String code);

    Optional<Link> visit(String code);
}
// endregion
