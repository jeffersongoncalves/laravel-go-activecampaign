package activecampaign_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	ac "github.com/jeffersongoncalves/laravel-go-activecampaign"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{ac.New()}}, laraveltest.Env(map[string]string{
		"ACTIVECAMPAIGN_API_URL": "https://acme.api-us1.com/",
		"ACTIVECAMPAIGN_API_KEY": "key",
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestContactsListsAndTags(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"contact": map[string]any{"id": "1"}}))
	ctx := client.Context()
	api := ac.From(ctx)
	for _, call := range []func() (ac.Result, error){
		func() (ac.Result, error) {
			return api.Contacts().List(ctx, url.Values{"email": {"a@b.c"}, "limit": {"5"}})
		},
		func() (ac.Result, error) { return api.Contacts().Sync(ctx, ac.M{"email": "a@b.c", "firstName": "Ann"}) },
		func() (ac.Result, error) { return api.Lists().Unsubscribe(ctx, 3, "9") },
		func() (ac.Result, error) { return api.Tags().AddToContact(ctx, 4, 9) },
		func() (ac.Result, error) { return api.Webhooks().Create(ctx, "hook", "https://x.test", nil, nil) },
	} {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}

	sent := fake.Sent()
	if sent[0].URL != "https://acme.api-us1.com/api/3/contacts?email=a%40b.c&limit=5&offset=0" || sent[0].Header.Get("Api-Token") != "key" {
		t.Errorf("contacts = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].URL != "https://acme.api-us1.com/api/3/contact/sync" || !strings.Contains(string(sent[1].Body), `"firstName":"Ann"`) {
		t.Errorf("sync = %s %s", sent[1].URL, sent[1].Body)
	}
	if !sameJSON(sent[2].Body, `{"contactList":{"list":"3","contact":"9","status":2}}`) {
		t.Errorf("unsubscribe = %s", sent[2].Body)
	}
	if !sameJSON(sent[3].Body, `{"contactTag":{"contact":"9","tag":"4"}}`) {
		t.Errorf("tag = %s", sent[3].Body)
	}
	if !strings.Contains(string(sent[4].Body), `"sources":["public","admin","api","system"]`) {
		t.Errorf("webhook = %s", sent[4].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"title": "Email address already exists in the system"}}}).WithStatus(422))
	ctx := client.Context()
	api := ac.From(ctx)
	var arg *ac.ArgumentError
	if _, err := api.Contacts().Create(ctx, ac.M{"firstName": "x"}); !errors.As(err, &arg) {
		t.Errorf("no email = %v", err)
	}
	if _, err := api.Deals().Create(ctx, ac.M{"title": ""}); !errors.As(err, &arg) {
		t.Errorf("empty title = %v", err)
	}
	var apiErr *ac.APIError
	if _, err := api.Contacts().Create(ctx, ac.M{"email": "a@b.c"}); !errors.As(err, &apiErr) ||
		apiErr.Status != 422 || apiErr.Message != "Email address already exists in the system" {
		t.Errorf("create = %v", err)
	}
	if len(fake.Sent()) != 1 {
		t.Errorf("sent %d requests, want 1", len(fake.Sent()))
	}
}
