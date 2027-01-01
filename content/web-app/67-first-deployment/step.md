---
title: The first deployment
slug: first-deployment
section: deployment
summary: Bring the code to the server, get a certificate, and start the app.
---

## What you build

Pigura runs at your domain, with a certificate that every browser trusts.

## Build it

### A certificate

**Let's Encrypt** gives certificates away for free. It only wants to know whether the domain is yours. For that, it asks your server for a file with a secret content. The program **Certbot** arranges this:

```yaml file=compose.production.yaml change
```

The profile `tools` keeps `docker compose up` from starting it.

```properties file=.env.example change
```

If `COMPOSE_FILE` is in `.env`, you don't have to type `-f compose.production.yaml` on the server.

### Bring the code to the server

Git can push to any computer that you reach with SSH. On the server, create an empty repository. Sign in, and stay signed in:

```bash
ssh deploy@pigura.example
```

```bash
git init --bare -b main pigura.git
```

On your computer, commit everything and push it. The name of your branch must be `main`:

```bash
git remote add server deploy@pigura.example:pigura.git
```

```bash
git push server main
```

A repository with `--bare` has only the history, and no files to work with. So the server gets a second folder, with the files:

```bash
git clone pigura.git app && cd app
```

### The secrets

They exist only on the server. First, invent a password for the database there:

```bash
openssl rand -hex 24
```

Then write `.env`, for example with `nano .env`:

```properties
COMPOSE_FILE=compose.production.yaml
DOMAIN=pigura.example
DB_PASSWORD=the password from above
SMTP_SERVER=smtp.mail.example:587
SMTP_USER=your user at the mail provider
SMTP_PASSWORD=your password there
EMAIL_FROM="Pigura <hello@pigura.example>"
```

Only `deploy` may read it:

```bash
chmod 600 .env
```

PostgreSQL uses `DB_PASSWORD` only when it creates its data. If you change it later, you must also change it in the database.

### Start it

nginx needs the certificate to start, and Let's Encrypt needs a web server for its question. So for the first time, Certbot is the web server itself. `--dry-run` only practices:

```bash
docker compose run --rm -p 80:80 certbot certonly --standalone --cert-name pigura -d pigura.example --dry-run
```

If that works, repeat it without `--dry-run`. If it doesn't, look at your domain first. After several failures, Let's Encrypt makes you wait.

Then start everything. The first build takes a few minutes:

```bash
docker compose up -d --build
```

## Try it

1. Open your domain in the browser. Sign up, and upload a photo.
2. Ask for a new password. Does the email arrive?
3. Look at the containers, and at the log of the app:

   ```bash
   docker compose ps
   ```

   ```bash
   docker compose logs app
   ```

4. Restart the server with `ssh root@pigura.example reboot`. Pigura comes back by itself, because of `restart: unless-stopped`.

Read more: [how Let's Encrypt works](https://letsencrypt.org/how-it-works/).
