package com.example.pigura;

import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.core.userdetails.UserDetails;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

// region account
@RestController
class AccountController {
    @GetMapping("/account")
    String account(@AuthenticationPrincipal UserDetails user) {
        return "You are signed in as " + user.getUsername();
    }
}
// endregion
