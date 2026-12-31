package com.example.pigura;

import org.springframework.mail.SimpleMailMessage;
import org.springframework.mail.javamail.JavaMailSender;
import org.springframework.scheduling.annotation.Async;
import org.springframework.stereotype.Service;

// region mailer
@Service
class ResetMailer {
    private final JavaMailSender mail;

    ResetMailer(JavaMailSender mail) {
        this.mail = mail;
    }

    @Async
    public void send(String to, String link) {
        var message = new SimpleMailMessage();
        message.setFrom("hello@pigura.example");
        message.setTo(to);
        message.setSubject("Your new password for Pigura");
        message.setText("Open this link to choose a new password:\n\n" + link);
        mail.send(message);
    }
}
// endregion
