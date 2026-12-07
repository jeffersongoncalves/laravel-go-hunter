![Laravel Go Hunter](banners/laravel-go-hunter.png)

# Laravel Go Hunter

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-hunter?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-hunter/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-hunter/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-hunter/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-hunter?style=flat-square)](LICENSE.md)

[Hunter.io](https://hunter.io/api-documentation/v2) API v2 client for [Laravel for Go](https://go.laravel.com): domain search, email finder and verifier, email count, account, leads, leads lists and campaigns.

Go port of [jeffersongoncalves/laravel-hunter](https://github.com/jeffersongoncalves/laravel-hunter).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-hunter
```

```go
import "github.com/jeffersongoncalves/laravel-go-hunter"

laravel.Options{
	Packages: []laravel.Package{hunter.New()},
}
```

| Env | Default | |
|---|---|---|
| `HUNTER_API_KEY` | | API key, sent as the `api_key` query parameter |
| `HUNTER_BASE_URL` | `https://api.hunter.io/v2` | |

## Usage

```go
h := hunter.From(ctx)

found, err := h.FindEmail(ctx, "acme.com", "Ann", "Lee") // found["data"]["email"], ["score"]
h.DomainSearch(ctx, "acme.com", 10, "personal")         // 0 / "" are not sent
h.EmailCount(ctx, "acme.com", "")
h.VerifyEmail(ctx, "ann@acme.com")
h.Account(ctx)

h.Leads(ctx, 20, 0)
h.Lead(ctx, "42")
h.CreateLead(ctx, hunter.Lead{Email: "ann@acme.com", FirstName: "Ann", Company: "Acme"})
h.DeleteLead(ctx, "42")
h.LeadsLists(ctx, 0, 0)
h.LeadsList(ctx, "7")

h.Campaigns(ctx, 0, 0)
h.Campaign(ctx, "3")
h.StartCampaign(ctx, "3")
h.PauseCampaign(ctx, "3")

h.Get(ctx, "/discover", url.Values{"query": {"saas"}}) // any other endpoint
```

Results are the decoded JSON body. Errors come back as `error`: `ErrMissingArgument` (an empty required argument, nothing sent), `*APIError` with Hunter's first error `details`, the status and the body, or the HTTP error. `hunter.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
