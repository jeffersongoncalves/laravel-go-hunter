package hunter_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-hunter"
)

func client() *hunter.Client {
	cfg := hunter.DefaultConfig()
	cfg.APIKey = "key"
	return hunter.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{hunter.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"data": map[string]any{"email": "ann@acme.com", "score": 94}}))
	ctx := app.Context()
	h := client()

	found, err := h.FindEmail(ctx, "acme.com", "Ann", "Lee")
	if err != nil || found["data"].(map[string]any)["score"] != float64(94) {
		t.Fatalf("found = %v, %v", found, err)
	}
	if _, err := h.DomainSearch(ctx, "acme.com", 5, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.CreateLead(ctx, hunter.Lead{Email: "ann@acme.com", Company: "Acme"}); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.hunter.io/v2/email-finder?api_key=key&domain=acme.com&first_name=Ann&last_name=Lee" {
		t.Errorf("sent[0] = %s", sent[0].URL)
	}
	if sent[1].URL != "https://api.hunter.io/v2/domain-search?api_key=key&domain=acme.com&limit=5" {
		t.Errorf("sent[1] = %s", sent[1].URL)
	}
	if sent[2].Method != "POST" || sent[2].URL != "https://api.hunter.io/v2/leads?api_key=key" {
		t.Errorf("sent[2] = %s %s", sent[2].Method, sent[2].URL)
	}
	body, _ := sent[2].JSON[map[string]any]()
	if !reflect.DeepEqual(body, map[string]any{"email": "ann@acme.com", "company": "Acme"}) {
		t.Errorf("body = %v", body)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"errors": []any{map[string]any{"id": "authentication_failed", "details": "No user found for the API key supplied"}}}).WithStatus(401))
	ctx := app.Context()
	h := client()

	if _, err := h.FindEmail(ctx, "acme.com", " ", "Lee"); !errors.Is(err, hunter.ErrMissingArgument) {
		t.Errorf("err = %v", err)
	}
	_, err := h.Account(ctx)
	var api *hunter.APIError
	if !errors.As(err, &api) || api.Status != 401 || api.Message != "No user found for the API key supplied" {
		t.Errorf("err = %v", err)
	}
}
