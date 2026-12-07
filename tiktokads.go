// Package tiktokads is a TikTok Marketing API client for Laravel for Go: advertiser info,
// campaigns (list, create, status), ad groups, integrated reports and custom audiences.
package tiktokads

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ErrMissingAdvertiser is returned when no advertiser id is passed or configured.
var ErrMissingAdvertiser = errors.New("tiktokads: advertiser_id required (pass it or set TIKTOK_ADVERTISER_ID)")

// APIError is a refused call: an error status, or a body code other than 0.
type APIError struct {
	Code    int64 // the body's code, else the HTTP status
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tiktokads: TikTok API error (%d): %s", e.Code, e.Message)
}

// Result is a Marketing API answer: {"code": 0, "message": "OK", "data": {...}}.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	AccessToken  string // TIKTOK_ACCESS_TOKEN
	AdvertiserID string // TIKTOK_ADVERTISER_ID, the default advertiser
	APIVersion   string // TIKTOK_ADS_API_VERSION, default v1.3
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIVersion: "v1.3"} }

// Report holds the settings for Report.
type Report struct {
	Start, End time.Time
	Dimensions []string // default campaign_id
	Metrics    []string // default spend, impressions, clicks, conversion
	DataLevel  string   // default AUCTION_CAMPAIGN
	ReportType string   // default BASIC
}

// NewReport returns a report between two dates with the defaults.
func NewReport(start, end time.Time) Report {
	return Report{Start: start, End: end, Dimensions: []string{"campaign_id"},
		Metrics: []string{"spend", "impressions", "clicks", "conversion"}, DataLevel: "AUCTION_CAMPAIGN", ReportType: "BASIC"}
}

// Ads is the TikTok Marketing API client.
type Ads struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Ads {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Ads{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Ads { return &Ads{config: cfg} }

// Register reads TIKTOK_*.
func (a *Ads) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AccessToken = env.String("TIKTOK_ACCESS_TOKEN", "")
	cfg.AdvertiserID = env.String("TIKTOK_ADVERTISER_ID", "")
	cfg.APIVersion = env.String("TIKTOK_ADS_API_VERSION", cfg.APIVersion)
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Ads { return laravel.ServicesOf[*Ads](ctx) }

func (a *Ads) http() *httpclient.Client {
	return httpclient.BaseURL("https://business-api.tiktok.com/open_api/"+a.config.APIVersion).
		Header("Access-Token", a.config.AccessToken).AcceptJSON()
}

func (a *Ads) advertiser(id string) (string, error) {
	if id == "" {
		id = a.config.AdvertiserID
	}
	if id == "" {
		return "", ErrMissingAdvertiser
	}
	return id, nil
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body struct {
		Code    *int64
		Message *string
	}
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() || (body.Code != nil && *body.Code != 0) {
		e := &APIError{Code: int64(res.Status), Message: string(res.Body)}
		if body.Code != nil {
			e.Code = *body.Code
		}
		if body.Message != nil {
			e.Message = *body.Message
		}
		return nil, e
	}
	var result Result
	return result, json.Unmarshal(res.Body, &result)
}

// Get reads a Marketing API path.
func (a *Ads) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(a.http().Query(query).Get(ctx, path))
}

// Post writes to a Marketing API path.
func (a *Ads) Post(ctx context.Context, path string, data any) (Result, error) {
	return decode(a.http().JSON(data).Post(ctx, path))
}

func jsonList(items ...string) string {
	b, _ := json.Marshal(items)
	return string(b)
}

// AdvertiserInfo returns an advertiser's info ("" = the configured one).
func (a *Ads) AdvertiserInfo(ctx context.Context, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, "/advertiser/info/", url.Values{"advertiser_ids": {jsonList(id)}})
}

// Campaigns lists one page of an advertiser's campaigns.
func (a *Ads) Campaigns(ctx context.Context, page, pageSize int, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, "/campaign/get/", url.Values{"advertiser_id": {id},
		"page": {strconv.Itoa(page)}, "page_size": {strconv.Itoa(pageSize)}})
}

// CreateCampaign creates a campaign. budgetMode "" = BUDGET_MODE_DAY; budget 0 is left out.
func (a *Ads) CreateCampaign(ctx context.Context, name, objective, budgetMode string, budget float64, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	if budgetMode == "" {
		budgetMode = "BUDGET_MODE_DAY"
	}
	data := map[string]any{"advertiser_id": id, "campaign_name": name, "objective_type": objective, "budget_mode": budgetMode}
	if budget != 0 {
		data["budget"] = budget
	}
	return a.Post(ctx, "/campaign/create/", data)
}

// UpdateCampaignStatus sets campaigns' status (ENABLE, DISABLE, DELETE).
func (a *Ads) UpdateCampaignStatus(ctx context.Context, campaignIDs []string, status, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	return a.Post(ctx, "/campaign/status/update/", map[string]any{"advertiser_id": id, "campaign_ids": campaignIDs, "opt_status": status})
}

// AdGroups lists every ad group, or only the ones of campaignID when not "".
func (a *Ads) AdGroups(ctx context.Context, campaignID, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	query := url.Values{"advertiser_id": {id}}
	if campaignID != "" {
		query.Set("campaign_ids", jsonList(campaignID))
	}
	return a.Get(ctx, "/adgroup/get/", query)
}

// Report runs an integrated report.
func (a *Ads) Report(ctx context.Context, r Report, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	return a.Post(ctx, "/report/integrated/get/", map[string]any{
		"advertiser_id": id,
		"report_type":   r.ReportType,
		"dimensions":    r.Dimensions,
		"metrics":       r.Metrics,
		"data_level":    r.DataLevel,
		"start_date":    r.Start.Format(time.DateOnly),
		"end_date":      r.End.Format(time.DateOnly),
	})
}

// Audiences lists an advertiser's custom audiences.
func (a *Ads) Audiences(ctx context.Context, advertiserID string) (Result, error) {
	id, err := a.advertiser(advertiserID)
	if err != nil {
		return nil, err
	}
	return a.Get(ctx, "/dmp/custom_audience/list/", url.Values{"advertiser_id": {id}})
}
