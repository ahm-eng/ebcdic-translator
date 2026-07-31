# EBCDIC Translator Service

**Enterprise-grade mainframe data transformation service. Convert COBOL copybooks and EBCDIC files to modern JSON—at scale.**

[![CI](https://github.com/ahm-eng/ebcdic-translator/actions/workflows/ci.yml/badge.svg)](https://github.com/ahm-eng/ebcdic-translator/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/ahm-eng/ebcdic-translator)](https://goreportcard.com/report/github.com/ahm-eng/ebcdic-translator)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

---

## 🎯 What This Does

Mainframes (IBM z/OS) still run **220+ billion lines of COBOL code**—handling 80% of global transactions. But modern systems need JSON, not EBCDIC.

**This service solves that problem:**

- ✅ Converts **EBCDIC** → **UTF-8/JSON**
- ✅ Parses **COBOL copybooks** (including COMP, COMP-3, OCCURS, REDEFINES)
- ✅ Handles **millions of records** (streaming, no OOM)
- ✅ **Enterprise security** (tenant isolation, audit trails, encryption)
- ✅ **100% open-source** (Apache 2.0) with enterprise support options

---

## 🚀 Quick Start

### Prerequisites
- Go 1.22+
- Docker & Docker Compose
- Git

### Clone & Run
```bash
# Clone the repository
git clone https://github.com/ahm-eng/ebcdic-translator.git
cd ebcdic-translator

# Start all services (Postgres, MinIO, Redis, Temporal)
make docker-up

# Run the API server
make run-api

# In another terminal, run the worker
make run-worker

