---
title: Packages for models, views and handlers
slug: packages
section: organizing
deletes: galleries.go log.go pages.go render.go routes.go routes_test.go
summary: Give each part of the app its place, before there is more of it.
---

## What you build

Six Go files are still easy to follow. With users, sessions and photos, there will be many more. So you now give each part a place. The pages look the same afterwards, and the tests prove it.

## Build it

### Three jobs

Many web apps separate three jobs. The pattern is called **Model View Controller**, and you know it from Spring MVC:

- **Models** have the data and its rules, for example which galleries exist. They know nothing of HTTP or HTML.
- **Views** turn data into HTML. For now, that's the folder `templates`.
- **Handlers** connect both. They read the request, ask a model, and choose a view. Spring calls them controllers.

Afterwards, the project looks like this:

```text
pigura/
├── main.go
├── internal/
│   ├── handlers/
│   └── models/
└── templates/
```

A Go package is a folder (lesson 14). Only code of your own module can import packages below **`internal`**. The compiler checks that.

### The first model

Create the folders, and move the old files:

```bash
mkdir -p internal/handlers internal/models
mv galleries.go log.go pages.go render.go routes.go routes_test.go internal/handlers/
```

The galleries themselves get a new file:

```go file=internal/models/galleries.go
```

`Gallery` and `FindGallery` start with a capital letter, so other packages can use them. `examples` can't be used outside. When a database replaces it, the handlers won't notice.

The comments aren't only for people who open the file. `go doc ./internal/models` shows them, as Javadoc would.

### The handlers

`galleries.go`, `log.go`, `pages.go`, `render.go`, `routes.go` and `routes_test.go` are now in their new folder. In each of them, the first line becomes `package handlers`. In two files, that's all:

```go file=internal/handlers/log.go from=log.go change
```

```go file=internal/handlers/pages.go from=pages.go change
```

`showGallery` asks the model. Nothing outside needs it, so it stays lowercase:

```go file=internal/handlers/galleries.go from=galleries.go change
```

Only one function of this package is for others. `newRouter` becomes `Routes`:

```go file=internal/handlers/routes.go from=routes.go change
```

```go file=main.go change
```

An import names a folder, starting with the name of your module from `go.mod`.

### Tests run in another folder

`go run .` starts the app in the project's folder. But `go test` starts the tests of a package in the folder of that package, and there are no templates in it. So the path is now in a variable:

```go file=internal/handlers/render.go from=render.go change
```

```go file=internal/handlers/routes_test.go from=routes_test.go change
```

If a package has a function `TestMain`, Go calls it instead of the tests, and `m.Run()` starts them. A variable that tests change is a stopgap. In section 7, the templates become a part of the program, and it disappears.

The model gets a test of its own. It needs neither a server nor HTML:

```go file=internal/models/galleries_test.go
```

### Compared with Spring

Spring projects often have the packages `controller`, `service` and `repository`, or one package for each topic. In Java, a class must be `public` as soon as another package needs it, and then everybody can use it, unless you work with Java modules. `internal` sets a border in between.

Many Go projects also have packages by topic, such as `galleries` and `users`, instead of layers. Both work. This course uses layers, because you know them from Spring, and because an app of this size stays easy to follow with them.

There is another difference: Go packages must not import each other in a circle. Here, `handlers` imports `models`, and never the other way around. If a model seems to need a handler, the code is probably in the wrong place.

## Try it

1. Run all tests, and then the app. The three dots stand for all folders below this one:

   ```bash
   go test ./...
   ```

   ```bash
   go run .
   ```

2. In `showGallery`, write `models.examples[id]` instead of `models.FindGallery(id)`, and read the message.
3. Add this import to `internal/models/galleries.go`, and run `go build ./...`. Go shows you the whole circle:

   ```go
   import _ "example.com/pigura/internal/handlers"
   ```

Read more: [Organizing a Go module](https://go.dev/doc/modules/layout).
