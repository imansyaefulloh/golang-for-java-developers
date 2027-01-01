package com.example.pigura;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.config.annotation.method.configuration.EnableMethodSecurity;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.core.userdetails.User;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.security.web.SecurityFilterChain;

@Configuration
@EnableMethodSecurity // for @PreAuthorize
class SecurityConfig {
    // region encoder
    @Bean
    PasswordEncoder passwordEncoder() {
        return new BCryptPasswordEncoder();
    }
    // endregion

    // region users
    @Bean
    UserDetailsService userDetailsService(UserRepository users) {
        return email -> users.findByEmail(email.strip().toLowerCase())
                .map(user -> User.withUsername(user.getEmail()).password(user.getPasswordHash()).build())
                .orElseThrow(() -> new UsernameNotFoundException("not found"));
    }
    // endregion

    // region security
    @Bean
    SecurityFilterChain security(HttpSecurity http) throws Exception {
        return http
                .authorizeHttpRequests(requests -> requests
                        .requestMatchers("/account/**").authenticated()
                        .anyRequest().permitAll())
                .formLogin(form -> form.defaultSuccessUrl("/"))
                .headers(headers -> headers.cacheControl(cache -> cache.disable()))
                .build();
    }
    // endregion
}
