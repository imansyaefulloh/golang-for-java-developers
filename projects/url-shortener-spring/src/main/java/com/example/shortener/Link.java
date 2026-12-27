package com.example.shortener;

import java.time.OffsetDateTime;

record Link(String code, String url, OffsetDateTime createdAt, long visits) {}
