# Go Crypt

A collection of small Go examples and experiments focused on web
authentication, cryptography, and application security.

## Topics

This repository is used to explore concepts such as:

- User authentication
- Password hashing and encryption
- JSON Web Tokens (JWT)
- Hash-based Message Authentication Codes (HMAC)
- OAuth
- Secure web application patterns in Go

The examples are intended for learning, testing, and reference. They may be
kept intentionally small to make each concept easier to understand.

## Core Concepts

### Marshaling and Unmarshaling

Applications cannot send Go structs directly over a network. The data must
first be converted into a format that can be transmitted or stored.

- **Marshaling** converts a Go value into bytes, such as JSON or Protocol
  Buffers.
- **Unmarshaling** converts those bytes back into a Go value.

The example in `main.go` marshals a slice of Go structs into JSON:

```text
Go structs -> JSON bytes -> {"first":"Martin"}
```

This same process is used when writing JSON files, returning API responses, or
sending data between applications.

### REST, gRPC, and Protobuf

REST and gRPC provide different ways for applications to communicate. Both
need to marshal data before sending it across the network.

```text
REST: Go struct -> JSON bytes -> HTTP -> JSON bytes -> Go struct
gRPC: Go struct -> Protobuf bytes -> HTTP/2 -> Protobuf bytes -> Go struct
```

With REST, Go's `encoding/json` package commonly handles marshaling and
unmarshaling. With gRPC, generated code and the gRPC framework normally handle
the Protobuf conversion automatically.

For example, a ride-sharing system might use:

```text
Web or mobile client -- REST/JSON --> Public API
Public API ---------- gRPC -------> Trip service
Public API ---------- gRPC -------> Driver service
Public API ---------- gRPC -------> Payment service
```

REST with JSON is easy to inspect and is widely supported by clients. gRPC
offers compact messages, generated clients, and strongly typed service
contracts, making it especially useful for communication between internal
services. It can also be used between clients and services when the client
supports it.

Marshaling is the data-conversion step; REST or gRPC determines how that data
is exchanged.

> [!NOTE]
> This is a learning project. The code should be reviewed and adapted before
> being used in a production application.

## License

This project is available under the [MIT License](LICENSE).
