package com.example.pigura;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.scheduling.annotation.EnableAsync;

@EnableAsync
@SpringBootApplication
public class PiguraApplication {
    public static void main(String[] args) {
        SpringApplication.run(PiguraApplication.class, args);
    }
}
