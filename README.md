# ohm - piece with colors

<div align="center">

[![release](https://img.shields.io/github/v/release/asphaltbuffet/ohm)](https://github.com/asphaltbuffet/ohm/releases)
[![go.mod](https://img.shields.io/github/go-mod/go-version/asphaltbuffet/ohm)](go.mod)
[![license](https://img.shields.io/github/license/asphaltbuffet/ohm)](LICENSE)
[![Keep a Changelog](https://img.shields.io/badge/changelog-Keep%20a%20Changelog-orange)](https://keepachangelog.com/en/1.0.0/)

[![codecov](https://codecov.io/gh/asphaltbuffet/ohm/graph/badge.svg?token=GAOI9V2YPZ)](https://codecov.io/gh/asphaltbuffet/ohm)

</div>

 calculate electrical resistance of axial-lead (through-hole) resistors by color code

## Development

The tools come from a Nix dev shell. Run `direnv allow` or `nix develop`, then:

```sh
just dev   # lint and test
just fmt   # format
just       # list the other recipes
```

## References

- [IEC 60062](https://webstore.iec.ch/en/publication/25395)
- [RKM code](https://en.wikipedia.org/wiki/RKM_code)
- [Resistor code](https://en.wikipedia.org/wiki/Electronic_color_code#Resistor_code)
- https://eepower.com/resistor-guide/resistor-standards-and-codes/resistor-color-code/#
- https://www.codrey.com/resistor/resistor-color-code/
