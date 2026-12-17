# go-audible

Pure Go client for Audible authentication and API access.

This library supports OAuth + device registration, signed Audible API requests,
library browsing, download URL + license retrieval, chapter metadata, and AAX
activation bytes extraction.

[![Go Reference](https://pkg.go.dev/badge/github.com/mstrhakr/go-audible.svg)](https://pkg.go.dev/github.com/mstrhakr/go-audible)

## Features

- OAuth authentication with Amazon/Audible using PKCE
- Device registration and token refresh
- Audible request signing (`SHA256withRSA`)
- Library APIs (`GetLibrary`, `GetAllLibrary`, `GetBook`)
- Download/license APIs (`GetDownloadInfo`, `GetChapters`, `DownloadBook`)
- AAX activation bytes extraction (`GetActivationBytes`)
- Multi-marketplace support (US, UK, DE, FR, AU, CA, IT, IN, JP, ES, BR)

## Installation

```bash
go get github.com/mstrhakr/go-audible
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/mstrhakr/go-audible"
)

func main() {
    ctx := context.Background()
    client := audible.NewClient(audible.MarketplaceUS)

    // 1) Generate sign-in URL
    authURL, err := client.GetAuthURL()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Visit:", authURL.URL)

    // 2) Paste full redirect URL from the browser after sign-in
    var redirectURL string
    fmt.Print("Redirect URL: ")
    fmt.Scanln(&redirectURL)

    code, err := audible.HandleAuthRedirect(redirectURL)
    if err != nil {
        log.Fatal(err)
    }

    // 3) Exchange auth code for credentials
    err = client.Authenticate(ctx, audible.DeviceRegistrationRequest{
        AuthorizationCode: code,
        CodeVerifier:      authURL.CodeVerifier,
        DeviceSerial:      authURL.DeviceSerial,
    })
    if err != nil {
        log.Fatal(err)
    }

    // 4) Query library
    library, err := client.GetLibrary(ctx, audible.WithPageSize(10))
    if err != nil {
        log.Fatal(err)
    }

    for _, book := range library.Items {
        author := "Unknown"
        if len(book.Authors) > 0 {
            author = book.Authors[0].Name
        }
        fmt.Printf("%s by %s\n", book.Title, author)
    }
}
```

## Authentication Flow

1. Call `GetAuthURL()`.
2. User signs in at `authURL.URL`.
3. Capture full redirect URL from the browser.
4. Parse auth code with `HandleAuthRedirect(redirectURL)`.
5. Call `Authenticate(ctx, DeviceRegistrationRequest{...})`.
6. Persist credentials with `MarshalCredentials()` for reuse.

## Credential Persistence

```go
// Save credentials
data, err := client.MarshalCredentials()
if err != nil {
    return err
}
err = os.WriteFile("credentials.json", data, 0o600)

// Load credentials
data, err = os.ReadFile("credentials.json")
if err != nil {
    return err
}
err = client.UnmarshalCredentials(data)
```

`LoadCredentials` and `SaveCredentials` also support JSON files. Protect these
credentials as secrets.

## Library API

```go
// Paged library
library, err := client.GetLibrary(ctx,
    audible.WithPageSize(50),
    audible.WithSortBy("-PurchaseDate"),
)

// Entire library (auto-pagination)
allBooks, err := client.GetAllLibrary(ctx)

// The reported total can differ from the returned items due to Audible filters.
allBooks, total, err := client.GetAllLibraryWithTotal(ctx)

// Single book
book, err := client.GetBook(ctx, "B08G9PRS1K")
```

`purchase_date` may require adding `"relationships"` to the response groups.
Use `ParseDate` to parse Audible's date-only or RFC3339 timestamps. Choose
response groups carefully: Audible can filter out entries when some groups
are requested.

## Download API

```go
// Download metadata + license info
info, err := client.GetDownloadInfo(ctx, "B08G9PRS1K")
if err != nil {
    return err
}
fmt.Println("Content URL:", info.ContentURL)

// Chapters
chapters, err := client.GetChapters(ctx, "B08G9PRS1K")

// Stream download using your DownloadWriter implementation
_, err = client.DownloadBook(ctx, "B08G9PRS1K", writer)

// Optionally cancel if no content arrives for two minutes.
_, err = client.DownloadBookWithOptions(ctx, "B08G9PRS1K", writer,
    audible.WithDownloadIdleTimeout(2 * time.Minute))
```

For AAXC content, `info.LicenseResponse` may contain `Key` and `IV` for decryption.

## Rate-limit errors

When a signed API request receives HTTP 429 and its response body is read
successfully, it returns a `*audible.RateLimitError`. Use
`errors.Is(err, audible.ErrRateLimited)` to identify it, including through
wrappers; direct equality with the sentinel no longer works. Use `errors.As`
to access its `RetryAfter` field. This is the unparsed `Retry-After` header,
which may be empty or malformed; callers decide how to validate it and when
to retry. If the body cannot be read, the SDK returns a read error instead.
The SDK does not automatically retry these 429s. This behavior does not cover
authentication, token refresh, or CDN responses.

## Activation Bytes (AAX)

```go
activation, err := client.GetActivationBytes(ctx)
if err != nil {
    return err
}
fmt.Println("Activation bytes:", activation.ActivationBytes)
// ffmpeg -activation_bytes <bytes> -i book.aax -c copy book.m4b
```

## Supported Marketplaces

| Marketplace | Domain | Country |
| --- | --- | --- |
| `MarketplaceUS` | audible.com | United States |
| `MarketplaceUK` | audible.co.uk | United Kingdom |
| `MarketplaceDE` | audible.de | Germany |
| `MarketplaceFR` | audible.fr | France |
| `MarketplaceAU` | audible.com.au | Australia |
| `MarketplaceCA` | audible.ca | Canada |
| `MarketplaceIT` | audible.it | Italy |
| `MarketplaceIN` | audible.in | India |
| `MarketplaceJP` | audible.co.jp | Japan |
| `MarketplaceES` | audible.es | Spain |
| `MarketplaceBR` | audible.com.br | Brazil |

Use `GetMarketplace("us")` or `AllMarketplaces()` for lookup/discovery.

## Examples

- `examples/basic`: authentication + library listing
- `examples/download`: fetch metadata + download a title

## Behavioral Contracts

[Draft contracts](docs/contracts/README.md) map SDK ownership, observed
behavior, open decisions, and verification. Some narrow slices are approved,
but no whole contract has been approved or verified.

## License

MIT
