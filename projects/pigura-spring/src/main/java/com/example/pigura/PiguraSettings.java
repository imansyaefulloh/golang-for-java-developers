package com.example.pigura;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

// region settings
@Validated
@ConfigurationProperties("pigura")
record PiguraSettings(
        @NotNull @Pattern(regexp = "https?://.+") String baseUrl,
        @NotBlank String emailFrom) {}
// endregion
