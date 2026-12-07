// Package hunter is a Hunter.io API v2 client for Laravel for Go: domain search, email finder and
// verifier, email count, account, leads, leads lists and campaigns.
package hunter

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from HUNTER_* env vars.
type Config struct {
	// APIKey (HUNTER_API_KEY) is sent as the api_key query parameter.
	APIKey string
	// BaseURL (HUNTER_BASE_URL), default https://api.hunter.io/v2.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.hunter.io/v2"}
}

// ErrMissingArgument is returned, before sending anything, when a required argument is empty.
var ErrMissingArgument = errors.New("missing required argument")

// APIError is a call Hunter refused: its first error's details (or the raw body), the HTTP status
// and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Lead is a lead for CreateLead; empty fields are not sent.
type Lead struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Company   string `json:"company,omitempty"`
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads HUNTER_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("HUNTER_API_KEY", "")
	cfg.BaseURL = cmp.Or(env.String("HUNTER_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: the [%s] parameter is required", ErrMissingArgument, field)
	}
	return nil
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	q := url.Values{"api_key": {c.config.APIKey}}
	for k, v := range query {
		q[k] = v
	}
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).AcceptJSON().Query(q)
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message := cmp.Or(res.Text(), fmt.Sprintf("Hunter.io API request failed with status %d.", res.Status))
		if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if d, ok := first["details"].(string); ok {
					message = d
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Get calls any GET endpoint; the API key is added to query.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

// Post calls any POST endpoint with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

// Delete calls any DELETE endpoint.
func (c *Client) Delete(ctx context.Context, path string) (map[string]any, error) {
	return c.send(ctx, http.MethodDelete, path, nil, nil)
}

// params drops empty values.
func params(pairs ...string) url.Values {
	q := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			q.Set(pairs[i], pairs[i+1])
		}
	}
	return q
}

func number(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// DomainSearch returns the emails found for a domain; kind is personal or generic. Zero limit and
// empty kind are not sent.
func (c *Client) DomainSearch(ctx context.Context, domain string, limit int, kind string) (map[string]any, error) {
	if err := required(domain, "domain"); err != nil {
		return nil, err
	}
	return c.Get(ctx, "/domain-search", params("domain", domain, "limit", number(limit), "type", kind))
}

// EmailCount returns how many emails Hunter has for a domain.
func (c *Client) EmailCount(ctx context.Context, domain, kind string) (map[string]any, error) {
	if err := required(domain, "domain"); err != nil {
		return nil, err
	}
	return c.Get(ctx, "/email-count", params("domain", domain, "type", kind))
}

// FindEmail finds a person's email from their domain and name.
func (c *Client) FindEmail(ctx context.Context, domain, firstName, lastName string) (map[string]any, error) {
	if err := errors.Join(required(domain, "domain"), required(firstName, "first_name"), required(lastName, "last_name")); err != nil {
		return nil, err
	}
	return c.Get(ctx, "/email-finder", params("domain", domain, "first_name", firstName, "last_name", lastName))
}

// VerifyEmail checks an email's deliverability.
func (c *Client) VerifyEmail(ctx context.Context, email string) (map[string]any, error) {
	if err := required(email, "email"); err != nil {
		return nil, err
	}
	return c.Get(ctx, "/email-verifier", params("email", email))
}

// Account returns the account and its usage.
func (c *Client) Account(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/account", nil)
}

// Leads lists leads; zero limit and offset are not sent.
func (c *Client) Leads(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Get(ctx, "/leads", params("limit", number(limit), "offset", number(offset)))
}

func (c *Client) byID(ctx context.Context, method, path, id string) (map[string]any, error) {
	if err := required(id, "id"); err != nil {
		return nil, err
	}
	var body any
	if method == http.MethodPost {
		body = map[string]any{}
	}
	return c.send(ctx, method, strings.Replace(path, "{id}", url.PathEscape(id), 1), nil, body)
}

func (c *Client) Lead(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodGet, "/leads/{id}", id)
}

// CreateLead saves a lead; Email is required.
func (c *Client) CreateLead(ctx context.Context, lead Lead) (map[string]any, error) {
	if err := required(lead.Email, "email"); err != nil {
		return nil, err
	}
	return c.Post(ctx, "/leads", lead)
}

func (c *Client) DeleteLead(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodDelete, "/leads/{id}", id)
}

// Campaigns lists campaigns; zero limit and offset are not sent.
func (c *Client) Campaigns(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Get(ctx, "/campaigns", params("limit", number(limit), "offset", number(offset)))
}

func (c *Client) Campaign(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodGet, "/campaigns/{id}", id)
}

func (c *Client) StartCampaign(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodPost, "/campaigns/{id}/start", id)
}

func (c *Client) PauseCampaign(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodPost, "/campaigns/{id}/pause", id)
}

// LeadsLists lists leads lists; zero limit and offset are not sent.
func (c *Client) LeadsLists(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Get(ctx, "/leads_lists", params("limit", number(limit), "offset", number(offset)))
}

func (c *Client) LeadsList(ctx context.Context, id string) (map[string]any, error) {
	return c.byID(ctx, http.MethodGet, "/leads_lists/{id}", id)
}
