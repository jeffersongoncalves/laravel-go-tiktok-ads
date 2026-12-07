![Laravel Go TikTok Ads](banners/laravel-go-tiktok-ads.png)

# Laravel Go TikTok Ads

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-tiktok-ads?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tiktok-ads/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-tiktok-ads/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tiktok-ads/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-tiktok-ads?style=flat-square)](LICENSE.md)

TikTok Marketing API client for [Laravel for Go](https://go.laravel.com): advertiser info, campaigns (list, create, status), ad groups, integrated reports and custom audiences.

Go port of [jeffersongoncalves/laravel-tiktok-ads](https://github.com/jeffersongoncalves/laravel-tiktok-ads). Where the PHP package returns `null` on failure, every method here returns an `error`: an error status or a body `code` other than 0 is a `*tiktokads.APIError`; a missing advertiser is `tiktokads.ErrMissingAdvertiser`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-tiktok-ads
```

```go
import tiktokads "github.com/jeffersongoncalves/laravel-go-tiktok-ads"

laravel.Options{
	Packages: []laravel.Package{tiktokads.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `TIKTOK_ACCESS_TOKEN` | | Sent as the `Access-Token` header |
| `TIKTOK_ADVERTISER_ID` | | Default advertiser |
| `TIKTOK_ADS_API_VERSION` | `v1.3` | |

## Usage

Methods that take an advertiser id use the configured one for `""`.

```go
ads := tiktokads.From(r)

info, err := ads.AdvertiserInfo(r, "")
campaigns, err := ads.Campaigns(r, 1, 20, "") // campaigns["data"]
created, err := ads.CreateCampaign(r, "Launch", "TRAFFIC", "", 50, "") // BUDGET_MODE_DAY; budget 0 is left out
ads.UpdateCampaignStatus(r, []string{"c1"}, "DISABLE", "")
groups, err := ads.AdGroups(r, "c1", "") // "" = every ad group

report := tiktokads.NewReport(start, end) // campaign_id; spend, impressions, clicks, conversion
report.Metrics = append(report.Metrics, "ctr")
stats, err := ads.Report(r, report, "")

audiences, err := ads.Audiences(r, "")
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
