// Package activecampaign is an ActiveCampaign API v3 client for Laravel for Go: contacts, lists,
// tags, deals, pipelines, campaigns, automations, webhooks and users.
package activecampaign

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is a missing required argument; nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "activecampaign: " + e.Message }

// APIError is a refused call: message (or the first error's title), the HTTP status and the
// whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "activecampaign: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// M is a JSON object of attributes.
type M = map[string]any

// Config holds the package settings.
type Config struct {
	// APIURL is ACTIVECAMPAIGN_API_URL, the account URL (https://<account>.api-us1.com).
	APIURL string
	// APIKey is ACTIVECAMPAIGN_API_KEY, sent as Api-Token.
	APIKey string
	// DefaultLimit is ACTIVECAMPAIGN_DEFAULT_LIMIT, the page size of list calls, default 20.
	DefaultLimit int
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{DefaultLimit: 20} }

// ActiveCampaign is the API client.
type ActiveCampaign struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *ActiveCampaign {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &ActiveCampaign{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *ActiveCampaign { return &ActiveCampaign{config: cfg} }

// Register reads ACTIVECAMPAIGN_*.
func (a *ActiveCampaign) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIURL = env.String("ACTIVECAMPAIGN_API_URL", "")
	cfg.APIKey = env.String("ACTIVECAMPAIGN_API_KEY", "")
	cfg.DefaultLimit = env.Int("ACTIVECAMPAIGN_DEFAULT_LIMIT", cfg.DefaultLimit)
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *ActiveCampaign { return laravel.ServicesOf[*ActiveCampaign](ctx) }

func (a *ActiveCampaign) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(a.config.APIURL, "/")+"/api/3").AcceptJSON().Header("Api-Token", a.config.APIKey)
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("ActiveCampaign API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["message"].(string); ok {
			e.Message = m
		} else if errs, ok := body["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if title, ok := first["title"].(string); ok {
					e.Message = title
				}
			}
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (a *ActiveCampaign) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(a.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (a *ActiveCampaign) Post(ctx context.Context, path string, body any) (Result, error) {
	return decode(a.http().JSON(body).Post(ctx, path))
}

// Put replaces at a path.
func (a *ActiveCampaign) Put(ctx context.Context, path string, body any) (Result, error) {
	return decode(a.http().JSON(body).Put(ctx, path))
}

// Delete deletes at a path.
func (a *ActiveCampaign) Delete(ctx context.Context, path string) (Result, error) {
	return decode(a.http().Delete(ctx, path))
}

// list adds limit (default DefaultLimit) and offset (default 0) unless filters set them.
func (a *ActiveCampaign) list(ctx context.Context, path string, filters url.Values) (Result, error) {
	query := url.Values{"limit": {strconv.Itoa(a.config.DefaultLimit)}, "offset": {"0"}}
	for k, v := range filters {
		query[k] = v
	}
	return a.Get(ctx, path, query)
}

func id(v any) string { return fmt.Sprint(v) }

func require(attributes M, key, message string) error {
	if v, ok := attributes[key]; !ok || v == nil || v == "" {
		return &ArgumentError{Message: message}
	}
	return nil
}

// Contacts is /contacts. Filters: email, search, listid, status, limit, offset.
func (a *ActiveCampaign) Contacts() Contacts { return Contacts{a} }

// Lists is /lists and list subscriptions.
func (a *ActiveCampaign) Lists() Lists { return Lists{a} }

// Tags is /tags and contact tags.
func (a *ActiveCampaign) Tags() Tags { return Tags{a} }

// Deals is /deals. Filters: search, filters[stage], filters[owner], limit, offset.
func (a *ActiveCampaign) Deals() Deals { return Deals{a} }

// Pipelines is /dealGroups.
func (a *ActiveCampaign) Pipelines() Pipelines { return Pipelines{a} }

// Campaigns is /campaigns.
func (a *ActiveCampaign) Campaigns() Campaigns { return Campaigns{a} }

// Automations is /automations.
func (a *ActiveCampaign) Automations() Automations { return Automations{a} }

// Webhooks is /webhooks.
func (a *ActiveCampaign) Webhooks() Webhooks { return Webhooks{a} }

// Users is /users.
func (a *ActiveCampaign) Users() Users { return Users{a} }

// Contacts manages contacts.
type Contacts struct{ a *ActiveCampaign }

// List lists contacts.
func (c Contacts) List(ctx context.Context, filters url.Values) (Result, error) {
	return c.a.list(ctx, "/contacts", filters)
}

// Get returns one contact.
func (c Contacts) Get(ctx context.Context, contactID any) (Result, error) {
	return c.a.Get(ctx, "/contacts/"+id(contactID), nil)
}

// Create creates a contact; attributes needs email.
func (c Contacts) Create(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "email", `The "email" attribute is required.`); err != nil {
		return nil, err
	}
	return c.a.Post(ctx, "/contacts", M{"contact": attributes})
}

// Update changes a contact.
func (c Contacts) Update(ctx context.Context, contactID any, attributes M) (Result, error) {
	return c.a.Put(ctx, "/contacts/"+id(contactID), M{"contact": attributes})
}

// Delete deletes a contact.
func (c Contacts) Delete(ctx context.Context, contactID any) (Result, error) {
	return c.a.Delete(ctx, "/contacts/"+id(contactID))
}

// Sync creates or updates a contact by email.
func (c Contacts) Sync(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "email", `The "email" attribute is required.`); err != nil {
		return nil, err
	}
	return c.a.Post(ctx, "/contact/sync", M{"contact": attributes})
}

// Lists manages lists and subscriptions.
type Lists struct{ a *ActiveCampaign }

// List lists the lists.
func (l Lists) List(ctx context.Context, filters url.Values) (Result, error) {
	return l.a.list(ctx, "/lists", filters)
}

// Get returns one list.
func (l Lists) Get(ctx context.Context, listID any) (Result, error) {
	return l.a.Get(ctx, "/lists/"+id(listID), nil)
}

// Create creates a list; attributes needs name.
func (l Lists) Create(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "name", `The "name" attribute is required.`); err != nil {
		return nil, err
	}
	return l.a.Post(ctx, "/lists", M{"list": attributes})
}

// Delete deletes a list.
func (l Lists) Delete(ctx context.Context, listID any) (Result, error) {
	return l.a.Delete(ctx, "/lists/"+id(listID))
}

func (l Lists) status(ctx context.Context, listID, contactID any, status int) (Result, error) {
	return l.a.Post(ctx, "/contactLists", M{"contactList": M{"list": id(listID), "contact": id(contactID), "status": status}})
}

// Subscribe adds a contact to a list.
func (l Lists) Subscribe(ctx context.Context, listID, contactID any) (Result, error) {
	return l.status(ctx, listID, contactID, 1)
}

// Unsubscribe removes a contact from a list.
func (l Lists) Unsubscribe(ctx context.Context, listID, contactID any) (Result, error) {
	return l.status(ctx, listID, contactID, 2)
}

// Tags manages tags. Filters: search, limit, offset.
type Tags struct{ a *ActiveCampaign }

// List lists tags.
func (t Tags) List(ctx context.Context, filters url.Values) (Result, error) {
	return t.a.list(ctx, "/tags", filters)
}

// Get returns one tag.
func (t Tags) Get(ctx context.Context, tagID any) (Result, error) {
	return t.a.Get(ctx, "/tags/"+id(tagID), nil)
}

// Create creates a tag; kind is contact (the usual) or template.
func (t Tags) Create(ctx context.Context, name, kind string) (Result, error) {
	if name == "" {
		return nil, &ArgumentError{Message: `The tag "name" is required.`}
	}
	return t.a.Post(ctx, "/tags", M{"tag": M{"tag": name, "tagType": kind}})
}

// Delete deletes a tag.
func (t Tags) Delete(ctx context.Context, tagID any) (Result, error) {
	return t.a.Delete(ctx, "/tags/"+id(tagID))
}

// AddToContact tags a contact.
func (t Tags) AddToContact(ctx context.Context, tagID, contactID any) (Result, error) {
	return t.a.Post(ctx, "/contactTags", M{"contactTag": M{"contact": id(contactID), "tag": id(tagID)}})
}

// RemoveFromContact takes the contact-tag id (from AddToContact), not the tag id.
func (t Tags) RemoveFromContact(ctx context.Context, contactTagID any) (Result, error) {
	return t.a.Delete(ctx, "/contactTags/"+id(contactTagID))
}

// Deals manages deals.
type Deals struct{ a *ActiveCampaign }

// List lists deals.
func (d Deals) List(ctx context.Context, filters url.Values) (Result, error) {
	return d.a.list(ctx, "/deals", filters)
}

// Get returns one deal.
func (d Deals) Get(ctx context.Context, dealID any) (Result, error) {
	return d.a.Get(ctx, "/deals/"+id(dealID), nil)
}

// Create creates a deal; attributes needs title.
func (d Deals) Create(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "title", `The "title" attribute is required.`); err != nil {
		return nil, err
	}
	return d.a.Post(ctx, "/deals", M{"deal": attributes})
}

// Update changes a deal.
func (d Deals) Update(ctx context.Context, dealID any, attributes M) (Result, error) {
	return d.a.Put(ctx, "/deals/"+id(dealID), M{"deal": attributes})
}

// Delete deletes a deal.
func (d Deals) Delete(ctx context.Context, dealID any) (Result, error) {
	return d.a.Delete(ctx, "/deals/"+id(dealID))
}

// Pipelines reads deal pipelines.
type Pipelines struct{ a *ActiveCampaign }

// List lists pipelines.
func (p Pipelines) List(ctx context.Context, filters url.Values) (Result, error) {
	return p.a.list(ctx, "/dealGroups", filters)
}

// Get returns one pipeline.
func (p Pipelines) Get(ctx context.Context, pipelineID any) (Result, error) {
	return p.a.Get(ctx, "/dealGroups/"+id(pipelineID), nil)
}

// Campaigns reads campaigns.
type Campaigns struct{ a *ActiveCampaign }

// List lists campaigns.
func (c Campaigns) List(ctx context.Context, filters url.Values) (Result, error) {
	return c.a.list(ctx, "/campaigns", filters)
}

// Get returns one campaign.
func (c Campaigns) Get(ctx context.Context, campaignID any) (Result, error) {
	return c.a.Get(ctx, "/campaigns/"+id(campaignID), nil)
}

// Automations reads automations and enrolls contacts.
type Automations struct{ a *ActiveCampaign }

// List lists automations.
func (au Automations) List(ctx context.Context, filters url.Values) (Result, error) {
	return au.a.list(ctx, "/automations", filters)
}

// Get returns one automation.
func (au Automations) Get(ctx context.Context, automationID any) (Result, error) {
	return au.a.Get(ctx, "/automations/"+id(automationID), nil)
}

// AddContact enrolls a contact in an automation.
func (au Automations) AddContact(ctx context.Context, automationID, contactID any) (Result, error) {
	return au.a.Post(ctx, "/contactAutomations", M{"contactAutomation": M{"contact": id(contactID), "automation": id(automationID)}})
}

// Webhooks manages webhooks.
type Webhooks struct{ a *ActiveCampaign }

// List lists webhooks.
func (w Webhooks) List(ctx context.Context, filters url.Values) (Result, error) {
	return w.a.list(ctx, "/webhooks", filters)
}

// Get returns one webhook.
func (w Webhooks) Get(ctx context.Context, webhookID any) (Result, error) {
	return w.a.Get(ctx, "/webhooks/"+id(webhookID), nil)
}

// Create creates a webhook; nil events = subscribe, nil sources = public, admin, api, system.
func (w Webhooks) Create(ctx context.Context, name, url string, events, sources []string) (Result, error) {
	if name == "" {
		return nil, &ArgumentError{Message: `The "name" attribute is required.`}
	}
	if url == "" {
		return nil, &ArgumentError{Message: `The "url" attribute is required.`}
	}
	if events == nil {
		events = []string{"subscribe"}
	}
	if sources == nil {
		sources = []string{"public", "admin", "api", "system"}
	}
	return w.a.Post(ctx, "/webhooks", M{"webhook": M{"name": name, "url": url, "events": events, "sources": sources}})
}

// Delete deletes a webhook.
func (w Webhooks) Delete(ctx context.Context, webhookID any) (Result, error) {
	return w.a.Delete(ctx, "/webhooks/"+id(webhookID))
}

// Users reads users.
type Users struct{ a *ActiveCampaign }

// Me returns the token's user.
func (u Users) Me(ctx context.Context) (Result, error) { return u.a.Get(ctx, "/users/me", nil) }

// List lists users.
func (u Users) List(ctx context.Context) (Result, error) { return u.a.Get(ctx, "/users", nil) }
