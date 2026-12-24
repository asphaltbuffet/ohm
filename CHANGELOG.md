# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).


## [0.3.1] - 2026-12-24

### Added

- `ohm --help` shows an example of `decode` and `encode`. [#20]

### Changed

- `ohm encode` treats E192 values as standard, noting those in neither E24 nor E96. A non-standard value also lists the nearest E192 value. [#30]

### Fixed

- Errors say what is accepted as well as naming the bad input, and a wrong band count says how many bands were read. A misplaced color is reported by its band number in the order typed, with the colors allowed there. `ohm encode --json` includes the value as `ohms`. [#20, #23]
- Orange, yellow and grey tolerance bands follow IEC 60062:2016. `ohm decode` reads them as ±0.05%, ±0.02% and ±0.01% instead of ±3%, ±4% and ±0.05%. `ohm encode --tolerance` now takes `0.01` (grey) and `0.02` (yellow), shows `0.05` as orange instead of grey, and rejects `3` and `4`. [#24]
- `ohm decode` accepts `sr`, the IEC 60757:2021 code for silver, and lists it first. `sv` still works. [#25]

[0.3.1]: https://github.com/asphaltbuffet/ohm/compare/v0.3.0...v0.3.1


## [0.3.0] - 2026-12-24

### Added

- `ohm decode` shows the tolerance and TCR that a marking states, as text and in `--json`. A 3-band resistor shows ±20%. [#14]
- `ohm decode` shows both readings of color bands that are valid from either end, and says when it reversed the bands. In `--json` these are `reversed_reading` and `reversed`. [#15]
- `ohm decode` reads EIA-96 SMD codes such as `01C` (10 kΩ ±1%). [#16]
- `ohm encode <value>` shows the color bands that state a value, typed as `4700`, `4.7k` or `4k7`. `--tolerance` chooses the bands shown. [#17]
- `ohm encode` also shows the 3-digit, 4-digit and EIA-96 SMD codes that state the value exactly. [#18]
- `ohm encode` says when a value is in neither E24 nor E96, and lists the nearest value of each. [#19]

### Changed

- **BREAKING:** `ohm decode <marking>` replaces `ohm calc` and its `c` and `calculate` aliases. The marking type is detected, so the `--axial` (`-a`) and `--smd` (`-s`) flags are gone. [#11]
- **BREAKING:** 1- and 2-digit SMD codes such as `10` are rejected. Only `0` and `00` (zero ohm) are still accepted. [#12]

### Fixed

- `ohm decode` reads 4-digit SMD codes such as `4701`, and rejects malformed markings with an error that names the input instead of panicking. [#12]
- `ohm decode` accepts a single color name such as `black`, no longer panics on `bk`, takes every printed color code (blue is `bu`, not `BL`), and names an unknown color along with the accepted ones. [#13]

[0.3.0]: https://github.com/asphaltbuffet/ohm/compare/v0.2.0...v0.3.0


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

