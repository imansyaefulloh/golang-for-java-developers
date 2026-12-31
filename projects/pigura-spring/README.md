# Pieces of Pigura in Spring

The Java code that the chapters of "Build a web app" show next to their Go code. It exists so that CI can compile and test it, and isn't a second version of the app. The app itself is in [`../pigura`](../pigura).

The tests need the database of [`../pigura`](../pigura), or another one in `DATABASE_URL`:

```bash
(cd ../pigura && docker compose up -d --wait)
mvn verify
```
