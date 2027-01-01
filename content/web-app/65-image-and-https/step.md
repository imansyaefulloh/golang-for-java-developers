---
title: An image, and HTTPS with nginx
slug: image-and-https
section: production
summary: Pack the app into an image, and put nginx with encryption in front of it.
---

## What you build

Pigura becomes a Docker image of about 33 MB. In front of it, nginx encrypts everything. You try both on your computer, exactly as they will run on the server.

## Build it

### The image

```dockerfile file=Dockerfile
```

The file has three parts:

- **`styles`** downloads the program of Tailwind, and creates the styles. The checksums make sure that it's the file that you expect.
- **`build`** compiles the app. `go.mod` comes first, so Docker downloads the modules again only if they change.
- **The last part** begins with `scratch`, which is empty. It has no shell and no tools that an attacker could use. The certificates are there because the app itself connects to a mail server.

`USER 65532` is an ordinary user without a name. The folder `/photos` belongs to this user, and a volume keeps its content when you replace the container.

```checksums file=tailwind.sha256
```

```gitignore file=.dockerignore
```

`.dockerignore` keeps your secrets and photos out of the image.

```yaml file=compose.yaml change
```

With the profile `app`, the app starts only if you ask for it. So `docker compose up` still gives you only the database and the mailbox.

### All of production

```yaml file=compose.production.yaml
```

- **Only nginx** has ports. Nobody reaches the app or the database from outside.
- **`:?`** stops Compose if a setting is missing.
- **`stop_grace_period`** gives the app a minute to finish. Docker's default is 10 seconds.

```properties file=.env.example change
```

```gitignore file=.gitignore change
```

### nginx

```nginx file=nginx/default.conf.template
```

nginx's image replaces `${DOMAIN}` at the start. These lines are easy to get wrong:

- **`Host $http_host`:** Without it, the app would see the host `pigura`. Then the protection from chapter 36 would refuse every form, because its origin wouldn't fit.
- **`resolve`:** A new container gets a new address. Without this word, nginx would remember the old one, and answer `502` after each deployment.
- **`client_max_body_size`:** nginx allows only 1 MB by default. Uploads would fail before the app sees them.
- **`access_log off`:** nginx logs whole addresses. That would include the secret in the link for a new password. The app logs only the path.
- **`Strict-Transport-Security`:** For a year, the browser uses only HTTPS for this domain, even if somebody types `http://`.

## Try it

1. Stop your app, and start it as an image. Then stop it again:

   ```bash
   docker compose --profile app up -d --build --wait
   ```

   ```bash
   docker compose --profile app stop app
   ```

2. For HTTPS on your computer, sign a certificate yourself:

   ```bash
   mkdir -p certs/live/pigura
   ```

   ```bash
   openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj /CN=localhost -addext subjectAltName=DNS:localhost -keyout certs/live/pigura/privkey.pem -out certs/live/pigura/fullchain.pem
   ```

3. Start all of production. The mail server doesn't exist, so emails fail, and the log says so:

   ```bash
   export DOMAIN=localhost DB_PASSWORD=only-for-trying SMTP_SERVER=mail.invalid:587 EMAIL_FROM=hello@pigura.example
   ```

   ```bash
   docker compose -f compose.production.yaml up -d --build
   ```

4. Open <https://localhost>. The browser warns you, because nobody it trusts has signed this certificate. Sign up, and upload a photo. Then open <http://localhost>, and watch the address.
5. Remove everything again, also the certificate:

   ```bash
   docker compose -f compose.production.yaml down -v
   ```

   ```bash
   rm -r certs
   ```

Read more: [nginx as a reverse proxy](https://docs.nginx.com/nginx/admin-guide/web-server/reverse-proxy/).
