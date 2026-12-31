package com.example.pigura;

import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;
import org.springframework.stereotype.Component;

@Component
class MemoryUsers implements UserStore {
    private final List<String> emails = new CopyOnWriteArrayList<>();

    @Override
    public void add(String email) {
        emails.add(email);
    }

    @Override
    public int count() {
        return emails.size();
    }
}
