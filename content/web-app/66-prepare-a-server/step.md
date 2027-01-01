---
title: Prepare a server and a domain
slug: prepare-a-server
section: deployment
summary: Make a fresh Ubuntu server ready, with a script that you can read.
---

## What you build

A server on the internet that runs Docker, accepts only your SSH key, and has a domain. If you don't want to rent one, read along. The app is complete without it.

## Build it

### What you need

- **A small server** with Ubuntu 26.04 and at least 1 GB of memory. Every provider of virtual servers has one. Give it your public SSH key when you order it.
- **A domain.** This course writes `pigura.example`, which nobody can own. Use your own name instead.

If you have no SSH key yet, create one:

```bash
ssh-keygen -t ed25519
```

The file that ends with `.pub` is the public one. The other one never leaves your computer.

### The domain

At the provider of your domain, create a record of type `A` with the IPv4 address of the server. If the server also has an IPv6 address, add a record of type `AAAA`. If you set `AAAA`, it must work, because Let's Encrypt prefers it.

It can take a while until everybody sees the new records. This shows what your computer sees:

```bash
getent hosts pigura.example
```

On a Mac, use `dig +short pigura.example`.

### Prepare the server

You could type all commands by hand. In a script, you can read them again in a year, and prepare a second server in the same way:

```bash file=deploy/prepare-server.sh
```

- **`set -euo pipefail`** stops the script at the first error.
- **Updates:** `unattended-upgrades` installs security updates by itself.
- **The user `deploy`** runs Pigura. Whoever may use Docker can also become `root` through it. So this user protects you from accidents, and not from a thief who has your key.
- **SSH only with keys:** Robots try passwords all day long. Now there is nothing to guess.
- **Memory on the disk:** Compiling needs more memory than running. Without it, a small server would stop the compiler.

There is no firewall in the script. Docker publishes its ports past the usual one of Ubuntu, `ufw`, which surprises many people. What protects you is that `compose.production.yaml` publishes only the ports 80 and 443. If your provider offers a firewall in front of the server, allow 22, 80 and 443 there.

## Try it

1. Run the script on the server. It takes a few minutes:

   ```bash
   ssh root@pigura.example 'bash -s' < deploy/prepare-server.sh
   ```

   Some providers give you the user `ubuntu`. Then write `ssh ubuntu@pigura.example 'sudo bash -s'`.

2. Restart the server, so that it uses the updated system:

   ```bash
   ssh root@pigura.example reboot
   ```

3. After a minute, sign in as `deploy`, and look at Docker:

   ```bash
   ssh deploy@pigura.example docker version
   ```

This script and the next two chapters were tried on a fresh Ubuntu 26.04 in a virtual machine, with the test server of Let's Encrypt. A real domain wasn't a part of that.

Read more: [installing Docker on Ubuntu](https://docs.docker.com/engine/install/ubuntu/).
