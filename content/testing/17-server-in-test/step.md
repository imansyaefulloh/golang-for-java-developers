---
title: A server inside the test
slug: server-in-test
section: client
summary: Test a client without the real service, and without a network.
---

## What you build

The second part begins. Your shop wants to know where its parcels are, and only the courier knows. You write a client for the courier's computer.

The courier is made up, but it behaves like many real services. You can't decide when it works, what it knows, or how fast it is. So the tests need something that you do control.

## Build it

```go file=courier/client.go
```

The client gets its `*http.Client` from outside. The program passes a normal one, and a test passes one that leads somewhere else. This one parameter makes everything in this part possible.

```go file=courier/client_test.go
```

- **`httptest.NewTestServer`** starts a server with your handler, and stops it after the test. The handler is an ordinary one, as in lesson 27.
- **`server.Client()`** sends every request to this server, whatever the address says. `courier.example` doesn't exist.
- **The network** is only in memory. No port is opened, so no firewall asks and no other program is in the way.

`NewTestServer` came with Go 1.27. In older code, you see `httptest.NewServer(handler)`, a server on a real port of your computer. It needs `defer server.Close()`, and its address is in `server.URL`.

In Java, WireMock does this job. It has its own language for answers and checks. In Go, you write a function:

```java java=CourierClientTest.java region=server
```

## Try it

1. Run `go test ./courier`.
2. In `Track`, change the path to `/v2/things/`. The test still passes. Why? Undo it.
3. Let the handler send the time as `"yesterday"`, and read the error.

The second point is a real gap. Our handler gives the same answer to every question. The next chapter closes the gap.

Read more: [`httptest.Server`](https://pkg.go.dev/net/http/httptest#Server).
