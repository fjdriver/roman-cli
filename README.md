# roman-cli

Convert integers and canonical Roman numerals from the shell.

```sh
go run . 1987 --to roman
# MCMLXXXVII

go run . MCMLXXXVII --to int
# 1987
```

## Install

```sh
go install github.com/fjdriver/roman-cli@latest
```

## Usage

```
roman [--to roman|int] VALUE
```

Flags can appear before or after VALUE.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--to` | `roman` | `roman` converts integer to numeral; `int` converts numeral to integer. |

Exit codes:

- `0` success
- `1` invalid value
- `2` flag or usage error

## Examples

Integer to Roman:

```sh
$ roman 3999 --to roman
MMMCMXCIX
```

Roman to integer:

```sh
$ roman MCMXCIV --to int
1994
```

Rejected values:

```sh
$ roman IIII --to int
roman: non-canonical numeral "IIII"
$ echo $?
1
```

## How it works

`IntToRoman` walks a fixed value table from 1000 down to 1 and appends symbols until the remainder is zero. `RomanToInt` parses longest symbols first, then converts the result back to a numeral and compares it with the input. That round trip rejects non-canonical forms such as `IIII`, `VX`, and `IM` while keeping the parser small.

Only values in `1..3999` are accepted. Input numerals must be uppercase canonical Roman numerals.

## Development

```sh
gofmt -w .
go test ./...
go vet ./...
```

Tests cover conversion tables, range checks, canonical validation, and CLI exit codes.

## Limitations

The CLI handles one value per invocation. It does not normalize lowercase input or accept additive non-canonical forms.

## License

MIT. See `LICENSE`.
