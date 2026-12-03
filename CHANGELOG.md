# Changelog

All notable maintenance updates to the `Elsevier-TACC` reproducibility repository are documented here.
Frozen empirical datasets (`data/`) and smart contracts (`contracts/`) are preserved verbatim for peer-review reproducibility.

## [1.0.2] - 2026-12-04

### Security
- Transaction signatures in `tacc-node` are ML-DSA-65 (FIPS 204, post-quantum, Go's `crypto/mldsa`) instead of ECDSA P-256, signed under the context `TACC-TX-v2`. An address is now the hex SHA-256 of the account's public key, and a transaction carries it in a new `public_key` field.
- A signature is now required. Before, it was checked only if it was exactly 128 hex characters, so a transaction with any other value (or none) could spend from any funded address. `/submit` now rejects it with 400 and `Execute` drops it. The benchmark's figures are unaffected: its filler transactions never applied (their sender holds no balance).
- Transactions carry a signed `nonce` (the sender's count of earlier transactions). The node applies a sender's transactions in nonce order, each exactly once, so a signed transfer can no longer be replayed: `/submit` rejects a stale nonce with 400 and `Execute` drops it. `GET /nonce?address=<address>` returns the next nonce.
- Go 1.27 is required (for `crypto/mldsa`). Frozen datasets and contracts are unchanged; the ECVRF sortition (no standardized post-quantum VRF) and `TACCVerifier.sol` (`ecrecover`, secp256k1 on the EVM) stay as published.

## [1.0.1] - 2026-11-27

### Added
- Rust unit tests in `tacc-core-rust` covering Lanczos log-factorial accuracy, Binomial/Hypergeometric `k_min == 199` parity with the Go solver, `AdaptiveController` `k >= k_min` safety floor & emergency rollback, deterministic RFC 9381 VRF sortition, and empirical `data/wan_latency_matrix.csv` loading.
- Strict `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `go vet ./...`, `go test -race -v ./...`, and automated empirical CSV/JSON dataset validation in GitHub Actions CI.

### Fixed
- Resolved all 10 `clippy` lints and removed the unused `serde_json` manifest dependency in `tacc-core-rust` without altering any mathematical or consensus behavior.
- Updated repository link in `README.md` to `https://github.com/omakasekim/Elsevier-TACC`.

## [1.0.0] - 2026-04-06

### Added
- Frozen Elsevier JPDC replication artifacts, Rust/Go consensus engines, Solidity contracts, and empirical datasets.
