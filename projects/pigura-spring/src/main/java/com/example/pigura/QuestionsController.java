package com.example.pigura;

import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;

@Controller
class QuestionsController {
    @GetMapping("/questions")
    String questions() {
        return "questions";
    }
}
