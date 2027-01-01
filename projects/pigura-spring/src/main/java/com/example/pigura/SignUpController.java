package com.example.pigura;

import jakarta.validation.Valid;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.validation.BindingResult;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.PostMapping;

// region constructor
@Controller
class SignUpController {
    private final UserStore users;

    SignUpController(UserStore users) {
        this.users = users;
    }
    // endregion

    // region valid
    record SignUp(@NotBlank @Email String email, @Size(min = 8, max = 72) String password) {}

    @PostMapping("/sign-up")
    String signUp(@Valid @ModelAttribute("signUp") SignUp form, BindingResult result) {
        if (result.hasErrors()) {
            return "sign-up";
        }
        users.add(form.email());
        return "redirect:/signed-up";
    }
    // endregion

    @GetMapping("/sign-up")
    String form(Model model) {
        model.addAttribute("signUp", new SignUp("", ""));
        return "sign-up";
    }
}
