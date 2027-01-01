# Spec: Build a web app, the second guided project (M4)

**Status:** approved by the owner on 2026-12-31. The rules of the [main spec](SPEC.md) apply here too, and this document only adds to them.

## Objective

After the lessons and the URL shortener, the reader builds a complete web app in Go: a photo gallery with pages, users, sessions, email, uploads and a deployment. The course has 26 sections and 72 chapters, and each chapter ends with something new that works.

The reader knows our 28 lessons and has built web apps in Java. New here is how Go does it without a framework like Spring.

## Where the curriculum comes from

The sections follow the topics and their order in [Web Development with Go](https://www.usegolang.com/) by Jon Calhoun, a proven course. Only the public list of topics on its home page is used.

- Never open, quote or use the course's lessons, free samples, videos, exercises or source code.
- Never copy its list of lesson titles. Our sections and chapters have their own names and their own division.
- The app, its name, design, tables, code, texts and pictures are our own.
- Our course isn't called "Web Development with Go". On the site, it is **Build a web app**.
- The first page of the course says: "The order of topics was inspired by Web Development with Go by Jon Calhoun. This site isn't affiliated with that course." It links to the course.

## The app: Pigura

*Pigura* is Indonesian for picture frame. People sign up, create galleries, upload photos, and publish a gallery or keep it private.

| Area | What it does |
|---|---|
| Pages | Home, contact and questions, with a shared layout and navigation |
| Accounts | Sign up, sign in, sign out, and reset a forgotten password by email |
| Galleries | Create, rename, publish and delete. Only the owner can change one or see a private one |
| Photos | Upload several JPEG, PNG, GIF or WebP files, show and delete them |
| Extras | Connect an account through OAuth, and import photos from web addresses |

### Data

| Table | Columns |
|---|---|
| `users` | `id`, `email` (unique, lowercase), `password_hash`, `created_at` |
| `sessions` | `token_hash` (primary key), `user_id`, `expires_at` |
| `password_resets` | `token_hash` (primary key), `user_id` (unique), `expires_at` |
| `galleries` | `id`, `user_id`, `title`, `published`, `created_at` |
| `connections` | `user_id` and `provider` (primary key together), `access_token`, `refresh_token`, `expires_at` |

`user_id` refers to `users`, and deleting a user deletes the rest. Photos are files in one folder per gallery, not rows.

### Technology

| Purpose | Choice | Reason |
|---|---|---|
| Router | `github.com/go-chi/chi/v5` | Groups and middleware. Section 3 compares it with the standard router |
| Database | PostgreSQL 18 and `github.com/jackc/pgx/v5` | As in the URL shortener |
| Migrations | `github.com/pressly/goose/v3` | Plain SQL files that can be embedded |
| Passwords | `golang.org/x/crypto/bcrypt` | Also the usual choice in Spring Security |
| OAuth, parallel work | `golang.org/x/oauth2`, `golang.org/x/sync/errgroup` | From the Go team |
| Pages | `html/template` | Standard library, escapes by context |
| Styles | Tailwind CSS 4, with its standalone program | Needs no Node |
| CSRF | `http.CrossOriginProtection` | Standard library, needs no hidden form fields |
| Random tokens | `crypto/rand.Text` | Standard library |
| Files | `os.Root` | Standard library, can't leave its folder |
| Email | `net/smtp`, with Mailpit as a local test mailbox | Readers need no email account |
| HTTPS | nginx, with free certificates from Let's Encrypt through Certbot | The owner's choice, and the most common setup. Renewal is part of the chapter |

Exact versions are fixed in the files, and checked again when each stage starts. A program that restarts the app after changes is chosen in the plan for stage 1. Any other dependency needs the owner's approval.

## Sections and chapters

**Run** marks chapters with a small program in both languages that runs on the site. The sandbox has only the standard libraries and no network, so everything else runs on the reader's computer. *Lesson* means that the chapter links to one of our lessons instead of explaining the topic again.

### Stage 1: The app answers on several pages

| Section | Chapters | Spring next to it |
|---|---|---|
| 1. First steps | 1. A page in the browser · 2. What a request contains **Run** (*lessons 14, 27*) | A controller |
| 2. More pages | 3. See changes at once · 4. A contact page and response headers · 5. Choose the page yourself, and answer "not found" **Run** · 6. What a handler is **Run** (*lesson 12*) | `DispatcherServlet` |
| 3. Routers | 7. Patterns of the standard router **Run** · 8. chi: parameters, groups and middleware · 9. First tests for the routes (*lesson 28*) | `@PathVariable`, filters |

### Stage 2: Styled pages and a sign-up form

| Section | Chapters | Spring next to it |
|---|---|---|
| 4. Templates | 10. Data in a page **Run** · 11. Why templates escape text **Run** · 12. All pages as templates | Thymeleaf |
| 5. Organizing the code | 13. Packages for models, views and handlers · 14. The way of a request, with a log | Packages by layer |
| 6. A package for views | 15. One place that renders pages · 16. Find broken templates at the start (*lesson 18*) | — |
| 7. Better views | 17. Templates inside the program · 18. A shared layout and navigation · 19. Tailwind, and questions from a list | Thymeleaf fragments |
| 8. The sign-up page | 20. A form and its route · 21. Handlers with dependencies (*lesson 12*) · 22. Read and check the form | Constructor injection, `@Valid` |

### Stage 3: Users stay signed in

| Section | Chapters | Spring next to it |
|---|---|---|
| 9. PostgreSQL | 23. A database in Docker · 24. Tables, types and constraints · 25. Read and change rows | — |
| 10. PostgreSQL from Go | 26. Connect, and check the connection · 27. Write rows, and stop SQL injection · 28. Read one row or many | `JdbcClient`, Spring Data JPA |
| 11. Passwords | 29. Hashes and salts **Run** · 30. bcrypt, tried in a small tool | `BCryptPasswordEncoder` |
| 12. Users | 31. A place for users · 32. Sign up for real · 33. Sign in | `UserDetailsService` |
| 13. Cookies | 34. Set and read a cookie **Run** · 35. Cookies that are hard to steal or change **Run** · 36. Stop requests from other sites | Spring Security's CSRF filter |
| 14. Sessions | 37. Tokens that nobody can guess **Run** · 38. Sessions in the database · 39. Recognize the user, and sign out | Spring Session |

### Stage 4: Password reset and good errors

| Section | Chapters | Spring next to it |
|---|---|---|
| 15. More SQL | 40. Relations and deleting together · 41. Joins · 42. Indexes, and insert or update | JPA relations |
| 16. Migrations | 43. Versions of a schema · 44. Migrations inside the program | Flyway |
| 17. The current user | 45. Values in a context **Run** (*lesson 25*) · 46. Load the user for every request · 47. Pages only for signed-in users | `@AuthenticationPrincipal`, a security filter chain |
| 18. Email | 48. Send an email to a test mailbox · 49. An email service, and settings from the environment | `JavaMailSender` |
| 19. Forgotten passwords | 50. Ask for a reset by email · 51. Choose a new password | `@Async` |
| 20. Better errors | 52. Recognize a taken email address (*lesson 18*) · 53. Messages on the page · 54. What users may read, and what goes to the log **Run** | `@ControllerAdvice` |

### Stage 5: Galleries and photos

| Section | Chapters | Spring next to it |
|---|---|---|
| 21. Galleries | 55. Store galleries · 56. Create and rename · 57. Lists and public pages · 58. Only the owner may, and deleting | `@PreAuthorize` |
| 22. Photos | 59. Show the files of a gallery · 60. File names from strangers **Run** · 61. Upload photos · 62. Check what a file really is, and delete it | `MultipartFile` |

### Stage 6: A real server, and extras

| Section | Chapters | Spring next to it |
|---|---|---|
| 23. Ready for production | 63. All settings in one place, and a `main` that can be tested · 64. Static files and small styles · 65. An image, and HTTPS with nginx | `@ConfigurationProperties` |
| 24. Deployment | 66. Prepare a server and a domain · 67. The first deployment · 68. Deploy with `git push`, logs and backups | — |
| 25. Extra: OAuth | 69. How OAuth works, with a provider of your own · 70. Connect a real account | Spring Security's OAuth client |
| 26. Extra: photos from the web | 71. Download safely from an address · 72. Several downloads at once (*lesson 23*) | — |

A title or the split inside a section may still change while writing. Adding or removing a section, or changing the total by more than five chapters, needs the owner's approval.

## Security

The course teaches people to store passwords and accept files, so its code must be right, not only simple.

- **Passwords:** at least 8 characters, and at most 72 bytes, because bcrypt reads no more. Signing in takes the same work and gives the same message for an unknown address and a wrong password.
- **Tokens** for sessions and resets are random, and the database contains only their SHA-256 hash. Resets work once, for one hour. A new password ends all sessions of the user.
- **Cookies** are `HttpOnly`, `SameSite=Lax`, and `Secure` in production.
- **"Forgot password"** gives the same answer whether or not the address has an account.
- **Galleries:** every change checks the owner on the server. A private gallery answers `404` to others.
- **Uploads:** limits for the size of a file and of a request. The app decides by content, not by file name, and chooses the stored name itself.
- **Downloads from addresses** given by users never reach the server's own network, also after a redirect, and have limits for time and size.
- **SQL** always uses parameters. **Pages** never turn off escaping for user input.
- **Secrets** come from the environment. The repository has only `.env.example`.
- The text names what is missing for a public service, such as limits for sign-in attempts, checking email addresses, and handling reports.

## On the site

- The course has its own part after the first project, at `/web-app/<chapter>`. Chapters have previous and next links and a "done" mark.
- The course page `/web-app` and the lesson menu show the 26 sections with their progress. Only the section to continue with is open. Sections that aren't written yet are listed as "coming", without a link.
- Pages use the format of the URL shortener: "What you build", "Build it" and "Try it", a wide column, Copy buttons, and Spring in closed blocks. Its three rules for Spring code also apply.
- **New: changes in a file.** A chapter often changes a few lines of a file that the reader already has. The text then shows only the changed lines and what is around them, computed at build time from the versions before and after. Marks and text show what is new or removed, not only color. A button copies the whole file.

### Where the code is

```
content/web-app/NN-name/step.md       the text
content/web-app/NN-name/files/        files that this chapter adds or changes, whole
content/web-app/NN-name/java, go, expected/   the program that runs on the site
projects/pigura/                      the app after the last written chapter, created by a script
projects/pigura-spring/               the Spring code that the chapters show
```

- The chapters are the only source. A script puts them together into `projects/pigura/`, and CI fails if the result differs.
- The text also says which files a chapter deletes and which commands it runs.
- `projects/check-steps.sh` is extended for both projects, not copied.

## Testing

| What | How |
|---|---|
| Every chapter | A script follows the course like a reader. After each chapter, the code is formatted, compiles, passes `go vet`, and passes its tests, also those with a database |
| The app | Handler tests with `httptest`, store tests against PostgreSQL, and email tests against Mailpit. At least 80% coverage for the packages with rules, such as users, sessions, galleries and photos |
| The whole app | A browser test from sign-up to a published photo, in the finished state of each stage from stage 3 |
| Attacks | Tests for SQL injection, scripts in a title, requests from other sites, other people's galleries, `../` in file names, wrong file types, and addresses in the server's network |
| Programs on the site | The lesson check, as for lessons |
| Spring code | Compiled and tested in CI |
| Pages of the site | The accessibility check in both themes, on desktop and phone |
| Deployment | Followed on a fresh Linux system in a virtual machine or container. A real domain and its certificate can't be tested this way, and the notes say so |

CI must stay usable: following all chapters should take at most 10 minutes. If it takes longer, it is split into parallel parts, without leaving out chapters.

## Boundaries

- **Always:** write the test first where the app gets new behavior. Check facts about Go, Spring and SQL in the official documentation. Say in a chapter when the code is simplified on purpose.
- **Ask first:** dependencies beyond the table, changes to the sandbox, and every release to `main`.
- **Never:** use material of the course beyond its public topic list. Run Pigura on the VPS as part of the site. Send real emails, or use real accounts or photos of people in tests.

## Delivery

Each stage gets its own tasks in `docs/tasks/`, and is written on `dev`. After stage 1, the work stops until the owner has read its nine chapters and approved the format. After each later stage, the owner decides about a release.

## Success criteria

- [ ] All 72 chapters are on the site, and CI follows them from an empty folder to the finished app.
- [ ] `docker compose --profile app up` in `projects/pigura/` starts the app, its database and the test mailbox.
- [ ] A person can sign up, upload photos, publish a gallery and reset the password, and every attack test passes.
- [ ] Every section has one or two Spring comparisons, except where the table shows none, and CI compiles them.
- [ ] The home page is still easy to scan on a phone and loads no chapter text.
- [ ] The owner has followed stage 1 by hand, and built the app from the site's texts by the end.

## Not included

Videos, exercises with solutions, a JavaScript framework, comments and likes, search, resizing photos, storage at a cloud provider, payments, and several servers at once.

## Answers from the owner

From 2026-12-31:

1. **Curriculum:** the same sections as the original course, with our own code and text, and never its paid content.
2. **Size:** about 70 chapters, 2 to 4 per section.
3. **Spring:** one or two comparisons per section, from a small project instead of a second app.
4. **Delivery:** six stages, with a review after sections 1 to 3.
5. **Extras:** GitHub and any web address instead of Dropbox.
6. **Name:** Pigura.
7. **Web server:** nginx instead of Caddy.
