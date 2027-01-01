package com.example.pigura;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.context.annotation.Profile;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.security.config.Customizer;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.oauth2.client.userinfo.DefaultOAuth2UserService;
import org.springframework.security.oauth2.client.userinfo.OAuth2UserRequest;
import org.springframework.security.oauth2.client.userinfo.OAuth2UserService;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.core.user.OAuth2User;

// region github
@Configuration
@Profile("github")
class GitHubLogin {
    @Bean
    Customizer<HttpSecurity> signInWithGitHub() {
        return http -> http.oauth2Login(Customizer.withDefaults());
    }

    @Bean
    OAuth2UserService<OAuth2UserRequest, OAuth2User> onlyConnectedAccounts(JdbcClient db) {
        var github = new DefaultOAuth2UserService();
        return request -> {
            var account = github.loadUser(request);
            var connected = db.sql("SELECT count(*) FROM connections WHERE service = 'GitHub' AND account_id = ?")
                    .param(account.getName()) // the number
                    .query(Integer.class).single();
            if (connected == 0) throw new OAuth2AuthenticationException("connect_first");
            return account;
        };
    }
}
// endregion
