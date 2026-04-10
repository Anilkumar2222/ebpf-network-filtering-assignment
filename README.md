# eBPF Network Filtering Assignment

## Problem 1
Drop TCP packets on a configurable port using XDP + eBPF.

## Problem 2
Allow traffic only on a specific port for a given process.

## Problem 3
Explain Go concurrency code (worker pool).

---

## Prerequisites
- Linux (kernel >= 5.x)
- clang, llvm
- bpftool
- Go 1.20+

---

## Build
```bash
cd problem1
make

cd ../problem2
make