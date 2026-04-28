# go-email-validator

Go port of [manishsaraan/email-validator](https://github.com/manishsaraan/email-validator).

**All credit goes to [Manish Saraan](https://github.com/manishsaraan)** and the original contributors. This package exists solely to replicate the same validation logic in Go — same regex, same length checks, same behavior.

## Why

Some systems run validation in Node.js using `email-validator`. When the same logic needs to run in Go (backend services, CLIs, etc.), results must be identical. Rather than write a new regex and risk divergence, this package mirrors the original exactly — the test suite is ported directly from the original repository and all cases must pass.

## Behavior

Intentionally matches the original package, including its known limitations:

- Quoted local parts (`"quoted"@example.com`) → rejected
- Bracketed IPs (`user@[127.0.0.1]`) → rejected
- Punycode TLDs (`sld.xn--3e0b707e`) → rejected

If you need full RFC 5321/5322 support, use a different library. This one is for consistency with `manishsaraan/email-validator`.

## Install

```bash
go get github.com/jorgeli/go-email-validator
```

## Usage

```go
import emailvalidator "github.com/jorgeli/go-email-validator"

emailvalidator.Validate("foo@bar.com")  // true
emailvalidator.Validate("bad@")         // false
```

## Original package

| | |
|---|---|
| Package | [manishsaraan/email-validator](https://github.com/manishsaraan/email-validator) |
| Author | [Manish Saraan](https://github.com/manishsaraan) |
| License | Unlicense |

## License

Unlicense — same as the original.
