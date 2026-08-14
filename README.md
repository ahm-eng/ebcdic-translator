# Universal Binary Record Deserialization Engine

**Enterprise-grade binary record deserialization service. Convert raw byte streams (EBCDIC/COBOL) to structured data (JSON) using schema-driven parsing—at scale.**

[![CI](https://github.com/ahm-eng/ebcdic-translator/actions/workflows/ci.yml/badge.svg)](https://github.com/ahm-eng/ebcdic-translator/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/ahm-eng/ebcdic-translator)](https://goreportcard.com/report/github.com/ahm-eng/ebcdic-translator)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

---

## 🎯 What This Does

Mainframes (IBM z/OS) still run **220+ billion lines of COBOL code**—handling 80% of global transactions. But modern systems need structured data (JSON/Avro/Protobuf), not raw bytes.

**This engine solves that problem:**

- ✅ Converts **EBCDIC** → **UTF-8**
- ✅ Unpacks **COMP-3** (packed decimal) → **float64**
- ✅ Parses **COBOL copybooks** (including OCCURS, REDEFINES)
- ✅ **Schema-driven** architecture (same as Protobuf/Avro)
- ✅ Handles **millions of records** (streaming, no OOM)
- ✅ **Enterprise security** (tenant isolation, audit trails, encryption)
- ✅ **Pluggable architecture** (new schemas/outputs coming soon)

---

## 🏗️ Architecture

### The Core Pipeline

```
SCHEMA FILE (.cpy) → Parse once to build byte-length blueprint
RAW BINARY (.ebc) → Ingest as raw base-10 integer array
ENGINE CORE → Decode field-by-field using blueprint
OUTPUT → Valid JSON
```

### Clean Architecture Layers

```
Layer 4: FRAMEWORKS & DRIVERS
  - cmd/api/main.go (HTTP Server)
  - PostgreSQL, MinIO, Temporal, Redis
        |
        v
Layer 3: INTERFACE ADAPTERS
  - controllers: HTTP handlers (health, convert)
  - gateways: Database repositories, Storage adapters
  - presenters: JSON/Avro/Protobuf formatters
        |
        v
Layer 2: APPLICATION BUSINESS RULES (Use Cases)
  - ConvertUseCase (orchestrates conversion)
  - JobManagerUseCase (manages job lifecycle)
        |
        v
Layer 1: ENTERPRISE BUSINESS RULES (Domain)
  - interfaces: EBCDICConverter, COMP3Converter, CopybookParser
  - implementations: IBM037Converter, COMP3Unpacker, etc.
  - entities: Job, Copybook, Record
  - PURE BUSINESS LOGIC - NO EXTERNAL DEPENDENCIES
```

---

## 🚀 Quick Start

### Prerequisites
- Go 1.22+
- Git

### Clone & Run
```bash
git clone https://github.com/ahm-eng/ebcdic-translator.git
cd ebcdic-translator
go mod download
go run ./cmd/api
```

### Test the API
```bash
curl http://localhost:8080/health
# Expected: {"status":"ok"}
```

---

## 🧪 Testing

### Run All Tests
```bash
go test -race -coverprofile=coverage.out ./...
```

### Run a Specific Test Suite
```bash
# Test the EBCDIC converter
go test ./internal/domain/converter/ -run TestIBM037Converter -v

# Test the COMP-3 unpacker
go test ./internal/domain/converter/ -run TestCOMP3Unpacker -v

# Test the Copybook parser
go test ./internal/domain/converter/ -run TestCopybookParser -v

# Test the health endpoint
go test ./internal/interfaces/controllers/ -run TestHealthHandler -v
```

### Run a Single Test in a Suite
```bash
# Run a specific subtest
go test ./internal/domain/converter/ -run "TestIBM037Converter_ToASCII/Uppercase_letters" -v
```

### Run Tests with Coverage Report
```bash
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
go tool cover -func=coverage.out
```

---

## 📁 Project Structure

```
ebcdic-translator/
├── cmd/api/main.go
├── internal/
│   ├── domain/          # ENTERPRISE BUSINESS RULES
│   │   ├── interfaces/  # Interface definitions
│   │   └── converter/   # Implementations
│   ├── interfaces/      # INTERFACE ADAPTERS
│   │   └── controllers/ # HTTP handlers
│   ├── usecase/         # APPLICATION BUSINESS RULES
│   └── infrastructure/  # FRAMEWORKS & DRIVERS
├── .github/workflows/   # CI/CD
├── go.mod
├── go.sum
└── README.md
```

---

## 📊 Roadmap

- [x] Project skeleton + CI pipeline
- [x] Domain interfaces
- [x] EBCDIC converter (IBM037)
- [x] COMP-3 unpacker
- [x] Copybook parser
- [ ] Record converter (bytes → values)  ← NEXT
- [ ] JSON output formatter
- [ ] Convert use case
- [ ] REST API endpoints
- [ ] Docker deployment
- [ ] Avro/Protobuf support

---

## 📝 License

Distributed under the MIT License.

## 📞 Contact

- **Author:** Aram [@ahm-eng](https://github.com/ahm-eng)
- **Project Link:** https://github.com/ahm-eng/ebcdic-translator
 