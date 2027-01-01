package com.example.shop;

import java.time.Clock;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;

@SpringBootApplication
public class Shop {
    public static void main(String[] args) {
        SpringApplication.run(Shop.class, args);
    }

    @Bean
    Clock clock() {
        return Clock.systemUTC();
    }

    /** Stands for the client of the courier, which the Go course writes itself. */
    @Bean
    Courier courier() {
        return name -> {
            throw new IllegalStateException("there is no courier");
        };
    }
}
