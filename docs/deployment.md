# Deployment guide

The site runs on a VPS at <https://golang-for-java-developers.imans.dev>. After a merge into `main`, GitHub Actions builds the images and asks the VPS to release one commit. The VPS never builds the site.

```
visitor -> VPS nginx (HTTPS) -> 127.0.0.1:3300 -> web -> api <- runners in gVisor
```

## Before you start

The VPS needs Docker with Compose, the gVisor runtime, nginx, Certbot, git and curl. The other courses already use all of them. This checks gVisor:

```bash
docker run --rm --runtime=runsc hello-world
```

The domain must point to the VPS. Port 3300 and the network `10.213.78.0/28` must be free. Both commands should print nothing:

```bash
sudo ss -ltnH 'sport = :3300'
```

```bash
docker network inspect $(docker network ls -q) --format '{{.Name}} {{range .IPAM.Config}}{{.Subnet}}{{end}}' | grep '10\.213\.78\.'
```

## Set up once

### 1. Get the project

```bash
sudo install -d -o "$USER" -g "$USER" /opt/golang-for-java-developers
```

```bash
git clone https://github.com/imansyaefulloh/golang-for-java-developers.git /opt/golang-for-java-developers
```

### 2. Measure the sandbox

Do this at a quiet time. It attacks a separate copy of the sandbox for about two minutes, and longer the first time, because it builds the images. Name the server's other sites, so they are watched meanwhile. Until `main` has the newest version, run `git checkout dev` first.

```bash
cd /opt/golang-for-java-developers && tests/sandbox/check.sh https://design-patterns.imans.dev
```

It must end with `PASSED`. Then measure 20 runs of each language. 95% should finish within 6 seconds:

```bash
deploy/load-test.py --own
```

Write both results into [decision 001](decisions/001-sandbox.md). If a check fails, or runs are too slow, stop here.

### 3. Create the settings

The api and the runners share a secret. It never leaves the server:

```bash
(umask 077; echo "RUNNER_SECRET=$(openssl rand -hex 32)" > /opt/golang-for-java-developers/.env)
```

### 4. Create a deploy user

If the server already has a user `deploy` for another project, choose another name here, such as `deploy-golang`, and use it in all later steps. That keeps the keys of both projects apart.

The first command prints nothing when it works. Membership of the `docker` group is as powerful as root. That's why the key in the next step may do one thing only.

```bash
sudo useradd --create-home --shell /bin/sh --groups docker deploy-golang
```

```bash
sudo chown -R deploy-golang:deploy-golang /opt/golang-for-java-developers
```

### 5. Create the deploy key

**On your own computer, not on the VPS,** create a key without a passphrase, only for this purpose. It goes into your home folder, so it can't end up in the repository:

```bash
ssh-keygen -t ed25519 -N "" -C "github-deploy-golang" -f ~/deploy_key
```

Still on your own computer, print the line that the VPS needs:

```bash
echo "restrict,command=\"/opt/golang-for-java-developers/deploy/deploy.sh\" $(cat ~/deploy_key.pub)"
```

**On the VPS,** create the folder for it, then open the file and paste that line:

```bash
sudo install -d -m 700 -o deploy-golang -g deploy-golang /home/deploy-golang/.ssh
```

```bash
sudo nano /home/deploy-golang/.ssh/authorized_keys
```

```bash
sudo chown deploy-golang:deploy-golang /home/deploy-golang/.ssh/authorized_keys && sudo chmod 600 /home/deploy-golang/.ssh/authorized_keys
```

`restrict` turns off terminals and forwarding. `command` means that this key always runs the release script, whatever is asked for. The script accepts nothing but the SHA of a commit on `main`.

Check it from your own computer. This must answer `Expected a full 40-character commit SHA`, and not open a shell:

```bash
ssh -o IdentitiesOnly=yes -i ~/deploy_key deploy-golang@golang-for-java-developers.imans.dev
```

### 6. Configure GitHub

Run this on your own computer, in the project folder. It needs the `gh` command, logged in as the repository's owner:

```bash
deploy/setup-github.sh
```

It checks the server and the key first, and then:

1. creates the environment `production`, which only `main` may use
2. saves the server's access in it: the key, address, user and identity
3. protects `main`, so it needs a pull request and green checks
4. sets the variable `DEPLOY_ENABLED` to `true`, so merging into `main` releases the site. To switch releases off, set it to `false`

If the server is ever reinstalled, its identity changes. Then put the new fingerprint into the script and run it again. Afterwards, delete the two key files from your computer.

### 7. Turn on the address

```bash
sudo cp /opt/golang-for-java-developers/deploy/nginx/host-site.conf /etc/nginx/sites-available/golang-for-java-developers
```

```bash
sudo ln -s /etc/nginx/sites-available/golang-for-java-developers /etc/nginx/sites-enabled/
```

```bash
sudo nginx -t && sudo systemctl reload nginx
```

```bash
sudo certbot --nginx -d golang-for-java-developers.imans.dev --redirect
```

The address now answers over HTTPS with an nginx error, because nothing is released yet. Certbot's timer renews the certificate.

### 8. First release

Open a pull request from `dev` to `main`, wait for the checks, and merge it.

The first upload of an image can fail with "denied", right after GitHub has created its package. Run the failed job again until all three are uploaded.

If the release stops with "Could not download", open **Packages** on your profile and make `web`, `api` and `runner` of this project public. The server can't download private ones. Then run the failed job again.

### 9. Check it

From your computer. This uses up your runs for five minutes:

```bash
deploy/test-stack.sh https://golang-for-java-developers.imans.dev
```

On the VPS, at a quiet time. This shows how 10 visitors at once fare, and whether the other sites keep responding:

```bash
/opt/golang-for-java-developers/deploy/load-test.py --visitors 10 --watch https://design-patterns.imans.dev
```

#### Results from 2026-12-27

Measured on the live site, with the owner's other projects running. No limits were changed.

| | Result |
|---|---|
| One visitor, Java, all 28 lessons | Middle 3.0 s, 95% within 3.7 s, slowest 5.2 s |
| One visitor, Go, all 28 lessons | Middle 1.9 s, 95% within 4.2 s, slowest 5.7 s |
| 10 visitors who press "Run both" three times | 26 of 60 runs finished, and 34 were told that the site is busy. None failed in another way |
| Waiting time of the finished runs | Middle 18.1 s, 95% within 22.6 s |
| `design-patterns`, `exchange` and `imans.dev` meanwhile | 86 requests each, none failed, slowest 0.1 s |
| Highest load, least available memory | 7.5 on 2 CPUs, 4.9 GB |

One program runs at a time, so the site finishes about 18 programs a minute. That protects the other sites, but a busy moment means waiting.

## Release

Merge `dev` into `main`. When CI has passed, the Deploy workflow builds the images and releases them. There is no approval step, so check `dev` before you merge. If the new version doesn't become healthy, the VPS returns to the previous one and the workflow fails.

## Go back to an earlier version

Run the **Deploy** workflow by hand with the SHA of an earlier commit on `main`. `/opt/golang-for-java-developers/.deployed` contains the SHA that is running now.

Tried on 2026-12-27, back and forward again. Each way took less than three minutes. Visitors could notice it for about two seconds.

If GitHub isn't available, run this on the VPS. It works for the previous version, whose images are still there:

```bash
sudo -u deploy-golang /opt/golang-for-java-developers/deploy/deploy.sh <full SHA>
```

## Switch off running programs

If someone misuses the site, lessons can stay readable without the Run buttons. Add `API_RUNS=off` to `/opt/golang-for-java-developers/.env`, then run this. To switch runs on again, remove the line and repeat it:

```bash
cd /opt/golang-for-java-developers && sudo -u deploy-golang env IMAGE_TAG="$(cat .deployed)" docker compose -f compose.yaml -f compose.prod.yaml up -d --no-build --wait
```

## Look at logs and health

```bash
curl -s http://127.0.0.1:3300/api/health
```

```bash
docker logs --tail 100 golang-for-java-developers-api-1
```

```bash
docker logs --tail 100 golang-for-java-developers-web-1
```

The project's own logs never contain visitors' code or full IP addresses. The VPS's nginx has its own log for all sites. Each container keeps at most 30 MB, and a release starts with empty logs.

## Remove the site

The site stores nothing on the server, so everything can be recreated from GitHub.

```bash
cd /opt/golang-for-java-developers && IMAGE_TAG="$(cat .deployed)" docker compose -f compose.yaml -f compose.prod.yaml down
```

```bash
sudo rm /etc/nginx/sites-enabled/golang-for-java-developers && sudo systemctl reload nginx
```
