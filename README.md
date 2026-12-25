# ohm - piece with colors

Decode the value of a resistor from its color bands or SMD code, and encode a value as color bands and SMD codes.

<div align="center">

[![release](https://img.shields.io/github/v/release/asphaltbuffet/ohm)](https://github.com/asphaltbuffet/ohm/releases)
[![go.mod](https://img.shields.io/github/go-mod/go-version/asphaltbuffet/ohm)](go.mod)
[![license](https://img.shields.io/github/license/asphaltbuffet/ohm)](LICENSE)
[![ci](https://github.com/asphaltbuffet/ohm/actions/workflows/ci.yml/badge.svg)](https://github.com/asphaltbuffet/ohm/actions/workflows/ci.yml)
[![Keep a Changelog](https://img.shields.io/badge/changelog-Keep%20a%20Changelog-orange)](https://keepachangelog.com/en/1.0.0/)

[![codecov](https://codecov.io/gh/asphaltbuffet/ohm/graph/badge.svg?token=GAOI9V2YPZ)](https://codecov.io/gh/asphaltbuffet/ohm)

<img src="docs/demo.gif" width="760" alt="ohm decoding the bands yellow violet red, then encoding 4k7 as color bands and SMD codes">

</div>

## What It Is

A resistor states its value in color bands or a short SMD code, and both are easy to misread. `ohm` is a command-line
helper for identifying and choosing resistors: `decode` turns a marking into the value it states, and `encode` turns a
value into the markings that state it.

> [!NOTE]
> `ohm` covers resistors only: color bands, and 3-digit, 4-digit, `R` decimal and EIA-96 SMD codes. Color bands read
> from the wrong end can still be valid, so `decode` shows both readings when it cannot tell.

## Install

Download a package or archive for your platform from the
[latest release](https://github.com/asphaltbuffet/ohm/releases/latest), then install it:

```sh
sudo dpkg -i ohm_*.deb                     # Debian, Ubuntu
sudo rpm -i ohm-*.rpm                      # Fedora, RHEL
sudo apk add --allow-untrusted ohm_*.apk   # Alpine
tar -xzf ohm-*.tgz ohm                     # macOS and other Linux; then move ohm onto your PATH
```

Or build it with Go:

```sh
go install github.com/asphaltbuffet/ohm@latest
```

To verify the install, print the version:

```sh
ohm --version
```

## Usage

`ohm decode <marking>` prints the value of a resistor, plus any tolerance and TCR its marking states, from its color bands or its
SMD code. It works out which one you gave it: SMD codes contain digits, color names do not.

```console
$ ohm decode 472
4.7 kΩ
$ ohm decode yellow violet red
4.7 kΩ ±20%
270 kΩ ±20% (bands reversed)
$ ohm decode --no-humanize 4R7
4.7 Ω
$ ohm decode --json yellow violet red gold
{
  "ohms": 4700,
  "tolerance": 5
}
```

### SMD codes

| Code             | Example | Value                  |
|------------------|---------|------------------------|
| 3 or 4 digits    | `472`   | 4.7 kΩ                 |
| `R` decimal      | `4R7`   | 4.7 Ω                  |
| EIA-96           | `01C`   | 10 kΩ ±1%              |

An EIA-96 code is two digits from `01` to `96`, which stand for the E96 values 100 to 976, then a multiplier letter.
EIA-96 parts are 1%. Type the letter as a capital.

| Letter     | `Z`   | `Y`  | `X`, `S` | `A` | `B`, `H` | `C` | `D` | `E`  | `F`   |
|------------|-------|------|----------|-----|----------|-----|-----|------|-------|
| Multiplier | 0.001 | 0.01 | 0.1      | 1   | 10       | 100 | 1k  | 10k  | 100k  |

Some tables also list `R` as 0.01. `decode` reads `R` as the decimal point, so `01R` is 1 Ω.

### Reading direction

Color bands do not always show which end comes first. When they are valid read from either end, `decode` prints the
reading as typed, then the reversed one. In `--json` the second reading is under `reversed_reading`.

```console
$ ohm decode brown black red brown
1 kΩ ±1%
12 Ω ±1% (bands reversed)
```

When they are only valid backwards, the single reading is marked `(bands reversed)` (`"reversed": true` in `--json`).

### Typing colors

Give the bands in order, in any case, as full names, two-letter codes or joined codes. All three print the same value:

```console
$ ohm decode yellow violet red
4.7 kΩ ±20%
270 kΩ ±20% (bands reversed)
$ ohm decode ye vt rd
4.7 kΩ ±20%
270 kΩ ±20% (bands reversed)
$ ohm decode yevtrd
4.7 kΩ ±20%
270 kΩ ±20% (bands reversed)
```

A single `black` (or `bk`) band is a 0 Ω resistor.

| Color  | Code | Color            | Code       |
|--------|------|------------------|------------|
| black  | `bk` | violet, purple   | `vt`, `pu` |
| brown  | `bn` | grey, slate      | `gy`       |
| red    | `rd` | white            | `wh`       |
| orange | `og` | gold             | `gd`       |
| yellow | `ye` | silver           | `sr`, `sv` |
| green  | `gn` | pink             | `pk`       |
| blue   | `bu` |                  |            |

### Encoding a value

`ohm encode <value>` prints the color bands and SMD codes that state a value. Type it in ohms (`4700`), with a prefix (`4.7k`) or with
the prefix as the decimal point (`4k7`). The prefixes are `k`, `M` and `G`, and `R` marks ohms (`4R7`).

```console
$ ohm encode 4k7
yellow violet red gold (±5%)
yellow violet black brown brown (±1%)
472 (3-digit)
4701 (4-digit)
$ ohm encode 4.7k --tolerance 20
yellow violet red (±20%)
472 (3-digit)
4701 (4-digit)
$ ohm encode 10k --tolerance 1
brown black orange brown (±1%)
brown black black red brown (±1%)
103 (3-digit)
1002 (4-digit)
01C (EIA-96, ±1%)
$ ohm encode 0
black
000 (3-digit)
0000 (4-digit)
$ ohm encode --json 4700 --tolerance 20
{
  "ohms": 4700,
  "color_bands": [
    {
      "bands": [
        "yellow",
        "violet",
        "red"
      ],
      "tolerance": 20
    }
  ],
  "smd": [
    {
      "code": "472",
      "form": "3-digit"
    },
    {
      "code": "4701",
      "form": "4-digit"
    }
  ]
}
```

By default you get the 4-band marking at ±5% and the 5-band marking at ±1%, leaving out one that cannot state the value
exactly (`4k75` needs 5 bands). `--tolerance` (`-t`) shows both at that tolerance, except `20`, which is stated by 3
bands. A value says nothing about the temperature coefficient, so there is no 6-band output.

On a terminal, each band name is shown on its own color, readable on light and dark backgrounds. Piped or redirected
output is plain text. To turn color off on a terminal, pass `--no-color` or set `NO_COLOR`. `--no-color` and `NO_COLOR`
also apply to help and error messages.

The 3-digit, 4-digit and EIA-96 SMD codes follow, leaving out one that cannot state the value exactly (`4700` is not an
E96 value, so it has no EIA-96 code). EIA-96 states ±1%, so any other `--tolerance` leaves it out. The 3- and 4-digit
codes state no tolerance. A value that no color bands can state may still have a code (`ohm encode 4750 -t 20`).

A value in neither the E24 nor the E192 series is encoded as typed, never swapped for another, and followed by the
nearest E24, E96 and E192 values, or both neighbors if it is halfway between two:

```console
$ ohm encode 5k
green black red gold (±5%)
green black black brown brown (±1%)
502 (3-digit)
5001 (4-digit)
5 kΩ is not a standard value (E24 or E192)
nearest E24: 5.1 kΩ
nearest E96: 4.99 kΩ
nearest E192: 4.99 kΩ
```

A value in E192 but in neither E24 nor E96, such as `1.01`, is standard, and is noted as usually sold only at ±0.5% or
tighter.

## Development

The tools come from a Nix dev shell. Run `direnv allow` or `nix develop`, then:

```sh
just dev   # lint and test
just fmt   # format
just       # list the other recipes
```

`just demo` re-records the GIF at the top from [`docs/demo.tape`](docs/demo.tape).

`just lint` also scores this README with [awesome-github-readme](https://github.com/martybytes/awesome-github-readme).
To use its Claude Code skills, open `claude` here once and trust the folder, which adds the marketplace. Then run this
once per clone:

```sh
claude plugin install awesome-github-readme@martybytes --scope project
```

## References

- [IEC 60062](https://webstore.iec.ch/en/publication/25395)
- [RKM code](https://en.wikipedia.org/wiki/RKM_code)
- [Resistor code](https://en.wikipedia.org/wiki/Electronic_color_code#Resistor_code)
- [EEPower: resistor color code](https://eepower.com/resistor-guide/resistor-standards-and-codes/resistor-color-code/#)
- [Codrey: resistor color code](https://www.codrey.com/resistor/resistor-color-code/)

## License

[MIT](LICENSE)
