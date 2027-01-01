# Intent: Golang for Java Developers

Status: confirmed on 2026-12-27

- **Outcome:** A Codecademy-style site that teaches Go through Java. Each lesson has an explanation and the same task solved in Java and Go side by side. Both versions can be edited and run, with visible output.
- **User:** Iman first, then any Java developer who visits `golang-for-java-developers.imans.dev`. No account is needed.
- **Why now:** Iman wants to learn Go, and comparing it with Java, which Iman already knows, is faster than starting from zero.
- **Success:** Iman finishes the lessons and can build a URL shortener API with a database in Go.
- **Topics:** The basics, then what is different or unique in Go (pointers, goroutines, channels and so on), then a URL shortener as a multi-step guided project. The full project app runs locally through Docker Compose, not through the Run button.
- **Order:** About 5 lessons with the full lesson page and working Run buttons first. Then the remaining lessons, the public launch, and the URL shortener last.
- **Constraint:** Strangers' code must run safely on a VPS with 2 vCPUs and 8GB of RAM. Sandboxing, a queue and per-visitor limits are required.
- **Stack:** React, TypeScript, Vite, Tailwind CSS and shadcn/ui. Go backend. Docker Compose with nginx as the reverse proxy.
- **Out of scope:** Checked exercises (except the bug hunts of the testing course, since 2027-01-01), accounts, comparisons with PHP or Python, and running the full URL shortener in the browser.

## Accepted assumptions

- Lessons are in English.
- Java examples use a recent LTS version.
- Progress is remembered only in the visitor's browser.
