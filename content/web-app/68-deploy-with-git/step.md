---
title: Deploy with git push, logs and backups
slug: deploy-with-git
section: deployment
summary: Publish with one command, find errors, and be ready for a bad day.
---

## What you build

`git push server main` publishes a new version. The server renews its certificate, and saves your data every night.

## Build it

### Deploy

Git can run a program after each push, a **hook**:

```bash file=deploy/post-receive
```

```bash file=deploy/deploy.sh
```

- **First build, then replace.** If the code doesn't compile, the old version keeps running.
- **The check** asks nginx on the server itself, with the real certificate. So it finds a broken app, a broken nginx and a certificate that has ended.
- **`prune`** deletes old images. Otherwise, the disk is full one day.

While the containers change, a visitor may see an error for less than a second. Avoiding that takes two copies of the app, which this course leaves out.

### The certificate

It's valid for 90 days at most. This script does nothing until it's time for a new one:

```bash file=deploy/renew.sh
```

This time nginx is running, so Certbot puts the file for Let's Encrypt into a folder that nginx shows (`--webroot`).

### Backups

```bash file=deploy/backup.sh
```

`pg_dump` writes a consistent copy while the app is running. The name ends with `.part` until everything is saved, as with the uploads.

A backup that nobody has restored is only a hope. So the way back is a script, too:

```bash file=deploy/restore.sh
```

### Every night

```crontab file=deploy/crontab
```

`cron` reads the numbers as minute and hour. The backup starts at 3:17.

### Put it on the server

Commit the files, and push them a last time by hand:

```bash
git push server main
```

Then, on the server:

```bash
cd ~/app && git pull
```

```bash
cp deploy/post-receive ~/pigura.git/hooks/ && chmod +x ~/pigura.git/hooks/post-receive
```

```bash
crontab deploy/crontab
```

## Try it

1. Change a sentence on the home page, commit it, and push it with `git push server main`. Your terminal shows what the server does.
2. Go back to the version before. The server takes whatever is on `main`:

   ```bash
   git push --force server HEAD~1:main
   ```

   Tables don't go back. An old version still works if the new tables only **add** something. So deploy in two steps if you want to delete a column: first the code that doesn't need it, and later the migration.

3. Break something on purpose: write `log.Fatal("oops")` into `main`, and push. The site is down now, and the last lines tell you why. Go back as in step 2.
4. Somebody reports the error number `K7Q2ZP4M`. On the server, find it in the log:

   ```bash
   docker compose logs app | grep K7Q2ZP4M
   ```

5. On the server, save your data. Delete a gallery in the browser, and bring it back. Use the name that the first script shows:

   ```bash
   bash deploy/backup.sh
   ```

   ```bash
   bash deploy/restore.sh ~/backups/20261231-031700
   ```

6. If the disk of the server breaks, the backups are gone, too. So copy them to your computer from time to time:

   ```bash
   scp -r deploy@pigura.example:backups .
   ```

   They contain all data of your users. Keep them as safe as the server.

Read more: [`pg_dump`](https://www.postgresql.org/docs/18/app-pgdump.html), and [Git hooks](https://git-scm.com/docs/githooks#post-receive).
