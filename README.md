![Laravel Go ActiveCampaign](banners/laravel-go-activecampaign.png)

# Laravel Go ActiveCampaign

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-activecampaign?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-activecampaign/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-activecampaign/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-activecampaign/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-activecampaign?style=flat-square)](LICENSE.md)

ActiveCampaign API v3 client for [Laravel for Go](https://go.laravel.com): contacts, lists, tags, deals, pipelines, campaigns, automations, webhooks and users.

Go port of [jeffersongoncalves/laravel-activecampaign](https://github.com/jeffersongoncalves/laravel-activecampaign). A refused call is a `*activecampaign.APIError` (the body's `message` or first error `title`, the status and the whole body); a missing required argument is a `*activecampaign.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-activecampaign
```

```go
import ac "github.com/jeffersongoncalves/laravel-go-activecampaign"

laravel.Options{
	Packages: []laravel.Package{ac.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `ACTIVECAMPAIGN_API_URL` | | Account URL, `https://<account>.api-us1.com` |
| `ACTIVECAMPAIGN_API_KEY` | | Sent as `Api-Token` |
| `ACTIVECAMPAIGN_DEFAULT_LIMIT` | `20` | Page size of list calls (a `limit` filter overrides it) |

## Usage

Ids are `any` (`3` or `"3"`).

```go
api := ac.From(r)

contacts, err := api.Contacts().List(r, url.Values{"email": {"a@b.c"}})
api.Contacts().Sync(r, ac.M{"email": "a@b.c", "firstName": "Ann"}) // create or update by email
api.Lists().Subscribe(r, 3, contactID)
api.Tags().AddToContact(r, 4, contactID)
api.Deals().Create(r, ac.M{"title": "Enterprise", "value": 500000, "currency": "usd"})
api.Automations().AddContact(r, 7, contactID)
api.Webhooks().Create(r, "hook", "https://app.test/hooks/ac", nil, nil) // subscribe; public, admin, api, system
me, err := api.Users().Me(r)

// Anything else
result, err := api.Get(r, "/accounts", nil)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
