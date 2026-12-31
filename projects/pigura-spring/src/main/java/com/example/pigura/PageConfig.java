package com.example.pigura;

import org.springframework.boot.web.servlet.ServletRegistrationBean;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration
class PageConfig {
    @Bean
    ServletRegistrationBean<PageServlet> contact() {
        return new ServletRegistrationBean<>(new PageServlet(200, "Questions? Write to us."), "/contact");
    }
}
