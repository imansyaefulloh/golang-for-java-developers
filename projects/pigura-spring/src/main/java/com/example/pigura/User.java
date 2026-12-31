package com.example.pigura;

import java.time.OffsetDateTime;

record User(long id, String email, OffsetDateTime createdAt) {}
