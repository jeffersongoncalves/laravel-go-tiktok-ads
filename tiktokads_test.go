package tiktokads_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	tiktokads "github.com/jeffersongoncalves/laravel-go-tiktok-ads"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{tiktokads.New()}}, laraveltest.Env(map[string]string{
		"TIKTOK_ACCESS_TOKEN":  "tok",
		"TIKTOK_ADVERTISER_ID": "123",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsTheMarketingAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"code": 0, "message": "OK", "data": map[string]any{}}))
	ctx := client.Context()
	ads := tiktokads.From(ctx)
	day := func(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }
	for _, call := range []func() (tiktokads.Result, error){
		func() (tiktokads.Result, error) { return ads.AdvertiserInfo(ctx, "") },
		func() (tiktokads.Result, error) { return ads.CreateCampaign(ctx, "Launch", "TRAFFIC", "", 0, "999") },
		func() (tiktokads.Result, error) { return ads.AdGroups(ctx, "c1", "") },
		func() (tiktokads.Result, error) { return ads.Report(ctx, tiktokads.NewReport(day(1), day(30)), "") },
	} {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}

	sent := fake.Sent()
	if sent[0].URL != "https://business-api.tiktok.com/open_api/v1.3/advertiser/info/?advertiser_ids=%5B%22123%22%5D" ||
		sent[0].Header.Get("Access-Token") != "tok" {
		t.Errorf("info = %s %v", sent[0].URL, sent[0].Header)
	}
	var created map[string]any
	if json.Unmarshal(sent[1].Body, &created) != nil || created["advertiser_id"] != "999" ||
		created["budget_mode"] != "BUDGET_MODE_DAY" || created["budget"] != nil {
		t.Errorf("create = %s", sent[1].Body)
	}
	if !strings.Contains(sent[2].URL, "campaign_ids=%5B%22c1%22%5D") {
		t.Errorf("ad groups = %s", sent[2].URL)
	}
	var report struct {
		StartDate string `json:"start_date"`
		Metrics   []string
	}
	if json.Unmarshal(sent[3].Body, &report) != nil || report.StartDate != "2026-11-01" || report.Metrics[3] != "conversion" {
		t.Errorf("report = %s", sent[3].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"code": 40105, "message": "Access token is incorrect or has been revoked."}))
	ctx := client.Context()
	var api *tiktokads.APIError
	if _, err := tiktokads.From(ctx).Audiences(ctx, ""); !errors.As(err, &api) || api.Code != 40105 ||
		!strings.HasPrefix(api.Message, "Access token") {
		t.Errorf("Audiences = %v", err)
	}
	if _, err := tiktokads.WithConfig(tiktokads.DefaultConfig()).Campaigns(ctx, 1, 20, ""); !errors.Is(err, tiktokads.ErrMissingAdvertiser) {
		t.Errorf("no advertiser = %v", err)
	}
}
