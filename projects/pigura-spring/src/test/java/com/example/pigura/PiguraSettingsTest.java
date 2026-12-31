package com.example.pigura;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Test;
import org.springframework.boot.autoconfigure.AutoConfigurations;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.boot.test.context.runner.ApplicationContextRunner;
import org.springframework.boot.validation.autoconfigure.ValidationAutoConfiguration;

class PiguraSettingsTest {
    @EnableConfigurationProperties(PiguraSettings.class)
    static class Settings {}

    final ApplicationContextRunner app = new ApplicationContextRunner()
            .withConfiguration(AutoConfigurations.of(ValidationAutoConfiguration.class))
            .withUserConfiguration(Settings.class);

    @Test
    void readsTheSettings() {
        app.withPropertyValues("pigura.base-url=https://pigura.example", "pigura.email-from=hello@pigura.example")
                .run(context -> assertThat(context.getBean(PiguraSettings.class))
                        .isEqualTo(new PiguraSettings("https://pigura.example", "hello@pigura.example")));
    }

    @Test
    void namesAllProblems() {
        app.withPropertyValues("pigura.base-url=pigura.example")
                .run(context -> assertThat(context.getStartupFailure())
                        .rootCause()
                        .hasMessageContaining("baseUrl")
                        .hasMessageContaining("emailFrom"));
    }
}
