# Concurrent Order Processor

A high-performance, in-memory order processing service written in Go.
Designed to handle concurrent order submissions while guaranteeing sequential processing for individual users.

## 🚀 Key Features

* **Sharding (Partitioning):** Utilizes `UserID % WorkersCount` to distribute load.
    * **Benefit:** Achieves high concurrency for different users while maintaining strict sequential order processing for a single user (no race conditions on balance).
    * **No Global Blocking:** Heavy operations (simulated latency) are processed concurrently without blocking the entire system.
* **Non-blocking Submission:** The `Submit` method employs a `select` statement with `context.Context` support. It respects client timeouts and prevents the system from hanging if the internal buffers are full.
* **Graceful Shutdown:** Ensures **zero data loss**. Upon receiving `SIGTERM` or `SIGINT`, the service:
    1.  Stops accepting new orders.
    2.  Closes internal worker channels.
    3.  Waits for all workers to drain their buffers and finish processing before exiting.
* **Thread Safety:**
    * Verified with `go test -race`.
    * Uses `sync.RWMutex` strictly for memory access (balance map), not for business logic.
    * Uses `atomic` for state flags.
* **Code Quality:** Adheres to **Uber Go Style Guide**. Linted with `golangci-lint` (config included).

## 🛠 Tech Stack

* **Language:** Go 1.23+
* **Containerization:** Docker (Multistage build: Go Builder -> Alpine)
* **Tooling:** Make, GolangCI-Lint

## ⚙️ Getting Started

### Prerequisites

* Go 1.23+
* Docker (optional)
* Make (optional)

### Running via Make (Recommended)

```bash
# Run tests with race detector
make test

# Run the application locally
make run

# Build and run in Docker
make docker-build
make docker-run