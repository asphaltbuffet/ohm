# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).


## [0.2.0] - 2026-12-23

### Added

- `calc --json` prints the value as `{"ohms": 4700}`, and `--quiet` and `--plain` are new global flags.

### Changed

- Results go to stdout instead of stderr, and usage errors exit with code 2 instead of 1.
- One `ohm.1` manual page covers all commands.

### Removed

- The `version` command; use `--version`.
- The `--tolerance`, `--TCR` and `--verbose` flags of `calc`, which did nothing.

### Fixed

- Release builds report their version instead of `dev`, and the example in `calc --help` works.

[0.2.0]: https://github.com/asphaltbuffet/ohm/compare/v0.1.0...v0.2.0


## [0.1.0] - 2024-08-20

_🌱 Initial release_

[0.1.0]: https://github.com/asphaltbuffet/ohm/releases/tag/v0.1.0

