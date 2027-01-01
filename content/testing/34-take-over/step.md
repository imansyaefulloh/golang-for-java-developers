---
title: Start it and look around
slug: take-over
section: take-over
summary: Get an app without tests, and learn what it does before you change it.
copies: resi-rescue/shop
---

## What you build

Toko Melati, a shop in Bandung, has a small app for its parcels. It lists them, announces new ones at the courier, prints labels, and shows which parcels are late. Somebody wrote it in a hurry and then left. It works, and it has no tests. Now it is yours.

Over the next 17 chapters, you make it safe to change. It also has **six bugs**. You will find them with tests, and not by luck.

## Build it

### Copy the app

It is too long to show here, so take it from our repository, which you cloned for the bug hunts. Copy the folder `projects/resi-rescue/shop` into your project, next to `parcel` and `courier`. Leave the file `BUGS.md` beside it closed: it names all six.

The app uses PostgreSQL. Add its driver, `pgx`:

```bash
go get github.com/jackc/pgx/v5@v5.14.1
go mod tidy
```

### Start what it needs

It needs three neighbours. The first is a database, in a container of its own:

```bash
docker run --name resi-db -e POSTGRES_PASSWORD=practice -p 127.0.0.1:5433:5432 -d postgres:18-alpine
```

The second is the courier from chapter 22. Start it in `projects/resi-workshop`, and leave it running:

```bash
go run ./courier
```

The third is a printer. Ours is a program that writes each label into the file `labels.txt`. Install it from the same folder:

```bash
go install ./printer
```

### Start the app

It finds its settings in environment variables. Set them in the folder of your project:

```bash
export DATABASE_URL=postgres://postgres:practice@127.0.0.1:5433/postgres
export COURIER_URL=http://127.0.0.1:4010
export COURIER_KEY=only-for-practice
export SHOP_PASSWORD=practice
export PRINTER="$(go env GOPATH)/bin/printer"
go run ./shop
```

In PowerShell, write `$env:SHOP_PASSWORD = "practice"` instead of `export`. The passwords are for practice only, so they may be here. A real one never belongs into your code or its repository.

Open `http://127.0.0.1:4000`. The browser asks for a name, which doesn't matter, and a password, which is `practice`.

### Look around

Use the app like the people in the shop. Send a parcel, open its page, and print its label. Then read `shop/main.go` from top to bottom. It has one file, and each function does everything itself: it checks the password, asks the database, calls the courier, and writes HTML.

Don't repair anything yet. As long as there are no tests, each repair is a risk. And what looks wrong may be what somebody relies on.

## Try it

1. Send two parcels, one of them express, and compare their labels in `labels.txt`.
2. Which things does the code use without getting them from its caller? We count five kinds: the database, the HTTP client, the environment, the clock, and another program. Each one makes a test harder.
3. Write down what looks wrong to you, and keep the list. At the end, compare it with `BUGS.md`.

Read more: [places where old code can be changed](https://martinfowler.com/bliki/LegacySeam.html).
