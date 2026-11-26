# Changelog

All notable maintenance updates to the `Elsevier-TACC` reproducibility repository are documented here.
Frozen empirical datasets (`data/`) and smart contracts (`contracts/`) are preserved verbatim for peer-review reproducibility.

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
