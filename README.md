# go-production-starter

Go HTTP service with graceful shutdown and request tests.

**Developer preview · MIT**

Requires Go 1.22+. Run `go run .` then `curl http://127.0.0.1:8080/health`. SIGTERM initiates a ten-second drain. Health reports process liveness only.

## Check locally

```sh
go test -race ./...
```

See [next steps](ROADMAP.md) and [contribution guidance](CONTRIBUTING.md).
