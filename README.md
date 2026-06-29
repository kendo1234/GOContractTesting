# GOContractTesting

A lightweight proof-of-concept for **Pact-driven consumer-driven contract testing** in Go.

Two services share a contract file. The consumer defines what it expects; the provider proves it delivers exactly that — without either side needing to be live during the other's test run.

---

## Project Structure

```
.
├── consumer/
│   ├── client.go               # HTTP client (GetUser, GetUsers)
│   └── client_pact_test.go     # Generates the contract (pact file)
├── provider/
│   ├── server.go               # HTTP server with in-memory user store
│   └── provider_pact_test.go   # Verifies the contract against the real server
├── pacts/
│   └── UserConsumer-UserProvider.json  # The contract (local file-based broker)
├── Makefile
├── go.mod
└── go.sum
```

---

## Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.21+ | `brew install go` |
| Xcode CLT (macOS) | any | `xcode-select --install` |
| gcc / cc | any | included with Xcode CLT |

Pact Go uses CGO to call into `libpact_ffi` (a Rust-backed native library). No Docker or external broker is needed for this POC.

---

## Installation

### 1. Clone the repo

```bash
git clone https://github.com/kendo1234/GOContractTesting.git
cd GOContractTesting
```

### 2. Install Go dependencies

```bash
go mod download
```

### 3. Install the Pact FFI library

The native `libpact_ffi` library powers the mock server and verifier. Install it to `~/lib` (no sudo required):

```bash
make install-pact-lib
```

This downloads the correct binary for your OS/arch from the pact-foundation GitHub releases.

> **Note:** The library is installed to `~/lib/libpact_ffi.dylib` (macOS) or `~/lib/libpact_ffi.so` (Linux). The Makefile sets `DYLD_LIBRARY_PATH` / `CGO_LDFLAGS` automatically so you don't need to touch your system paths.

---

## Running the Contract Tests

Contract testing is a two-step workflow. **Order matters**: the consumer must run first to produce the contract file that the provider then verifies.

### Step 1 — Consumer test (generates the contract)

```bash
make consumer-test
```

The consumer test spins up a Pact mock server, runs the real HTTP client against it, and writes the matched interactions to `pacts/UserConsumer-UserProvider.json`. The consumer **never talks to the real provider**.

Expected output:

```
=== RUN   TestConsumerPact/get_existing_user_by_ID
=== RUN   TestConsumerPact/get_unknown_user_returns_404
=== RUN   TestConsumerPact/get_all_users
--- PASS: TestConsumerPact (0.03s)
```

### Step 2 — Provider test (verifies the contract)

```bash
make provider-test
```

The provider test starts the real `server.go` on a free OS-assigned port, then the Pact verifier replays every interaction from the JSON contract file against it — checking status codes, headers, and body matchers.

Expected output:

```
Verifying a pact between UserConsumer and UserProvider

  a request for a missing user
     Given user 99 does not exist
    returns a response which
      has status code 404 (OK)
      has a matching body (OK)

  a request for all users
     Given users exist
    returns a response which
      has status code 200 (OK)
      has a matching body (OK)

  a request for user 1
     Given user 1 exists
    returns a response which
      has status code 200 (OK)
      has a matching body (OK)

--- PASS: TestProviderPact
```

### Run both steps in sequence

```bash
make pact
```

---

## Running the Live Provider Server

To start the provider as a real HTTP server on port 8080:

```bash
make run-provider
# Provider listening on :8080

curl http://localhost:8080/users/1
# {"id":1,"name":"Alice","role":"admin"}

curl http://localhost:8080/users
# [{"id":1,...},{"id":2,...}]

curl http://localhost:8080/users/99
# {"error":"user not found"}
```

---

## How It Works

```
┌─────────────────────────────────────────────────────────────────┐
│                     CONSUMER SIDE (Step 1)                      │
│                                                                  │
│   client_pact_test.go                                            │
│         │  defines expected interactions (Given / Upon / Will)   │
│         ▼                                                        │
│   Pact Mock Server   ◄──── real UserClient makes HTTP calls      │
│         │  all interactions matched → writes contract file       │
│         ▼                                                        │
│   pacts/UserConsumer-UserProvider.json                           │
└──────────────────────────────┬──────────────────────────────────┘
                               │  contract file shared
┌──────────────────────────────▼──────────────────────────────────┐
│                     PROVIDER SIDE (Step 2)                       │
│                                                                  │
│   provider_pact_test.go                                          │
│         │  reads contract, sets up state handlers                │
│         ▼                                                        │
│   Pact Verifier  ──── replays each interaction ────► server.go   │
│         │  checks status, headers, body matchers                 │
│         ▼                                                        │
│         PASS / FAIL                                              │
└─────────────────────────────────────────────────────────────────┘
```

### Key concepts

| Concept | Where | Purpose |
|---------|-------|---------|
| **Interaction** | consumer test | Declares one request/response pair the consumer expects |
| **Given (provider state)** | consumer test → state handler | Pre-condition the provider must satisfy before a request |
| **Pact file** | `pacts/*.json` | The contract — human-readable JSON shared between teams |
| **State handler** | provider test | Sets up or tears down data to satisfy a `Given` clause |
| **Matchers** | both | Flexible matching (type, integer, array min-length) — not rigid value equality |

### Matchers used

| Matcher | Meaning |
|---------|---------|
| `matchers.String("Alice")` | Any string (example value: `"Alice"`) |
| `matchers.Integer(1)` | Any integer (example value: `1`) |
| `matchers.ArrayMinLike(..., 1)` | Array with at least 1 element, each matching the template |

---

## Adding a New Interaction

1. **In the consumer test**, add a new `.AddInteraction()` chain describing the new request/response.
2. **Run `make consumer-test`** — the pact file is regenerated with the new interaction.
3. **In the provider test**, add a matching entry to `StateHandlers` if the `Given` state is new.
4. **Run `make provider-test`** — the provider must satisfy the new interaction or the test fails.

---

## Scaling to a Real Broker

This POC uses a local file as the contract store. To use a hosted [Pact Broker](https://docs.pact.io/pact_broker) (or [PactFlow](https://pactflow.io)):

1. Replace `PactFiles` in the provider test with `BrokerURL`:
   ```go
   BrokerURL: "https://your-broker.pactflow.io",
   ```
2. In the consumer test, add publish config to `MockHTTPProviderConfig`:
   ```go
   PublishVerificationResults: true,
   BrokerURL: "https://your-broker.pactflow.io",
   ```
3. Set `PACT_BROKER_TOKEN` in your environment or CI secrets.

Everything else stays the same.

---

## Makefile Reference

| Target | Description |
|--------|-------------|
| `make consumer-test` | Run consumer tests and regenerate the pact file |
| `make provider-test` | Verify the pact file against the real provider server |
| `make pact` | Run consumer then provider (full workflow) |
| `make run-provider` | Start the provider HTTP server on :8080 |
| `make build` | Compile all packages |
| `make vet` | Run `go vet` |
| `make install-pact-lib` | Download `libpact_ffi` to `~/lib` |
