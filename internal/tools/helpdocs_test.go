package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeDocs serves a small docs site shaped like docs.erghi.ai (Docusaurus).
type fakeDocs struct {
	*httptest.Server
	pages map[string]string // read-only once serving

	mu       sync.Mutex
	paths    []string
	sawAuth  bool
	extraMap []string                                          // extra sitemap <loc> values
	override func(w http.ResponseWriter, r *http.Request) bool // may answer a request itself
}

func (d *fakeDocs) set(extraMap []string, override func(w http.ResponseWriter, r *http.Request) bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.extraMap, d.override = extraMap, override
}

func docPage(title, body string) string {
	return `<!doctype html><html><head><title data-rh=true>` + title + ` | Erghi Docs</title><script>var x="<p>not text</p>"</script></head>` +
		`<body><nav class=navbar><a href=/docs/help>Help</a></nav><main><article><nav class=breadcrumbs><a href=/>Home</a></nav>` +
		`<div class="theme-doc-markdown markdown"><header><h1>` + title + `</h1></header>` + body + `</div></article>` +
		`<nav class=pagination-nav><a href=/docs/help/billing>Next</a></nav></main><footer>Copyright</footer></body></html>`
}

func newFakeDocs(t *testing.T) *fakeDocs {
	t.Helper()
	d := &fakeDocs{pages: map[string]string{
		"/docs/help/faq": docPage("Questions and answers",
			`<p><strong>Do I need a card to sign up?</strong> No. Starter has a 14-day free trial.</p>`+
				`<p><strong>The chat bubble does not appear.</strong> See <a class="" href=/docs/help/connect-your-widget>Put the chat on your website</a>.</p>`+
				`<p>Still stuck? <a href=mailto:support@erghi.ai>support@erghi.ai</a>.</p>`),
		"/docs/help/connect-channels": docPage("Connect WhatsApp, email and Telegram",
			`<h2 class="anchor" id=whatsapp>WhatsApp<a href=#whatsapp class=hash-link aria-label="Direct link">&#8203;</a></h2>`+
				`<p>Open <strong>Channels</strong> and choose WhatsApp. WhatsApp needs a Meta business account.</p><ul><li>Scan the code<li>Send a test message</ul>`),
		"/docs/product/billing": docPage("Billing", `<p>Plans: Starter and Growth. When you reach a limit the assistant hands off.</p>`),
		"/docs/api/webhooks":    docPage("Webhooks API", `<p>POST /api/v1/webhooks creates a webhook. <code>secret</code> signs deliveries.</p>`),
	}}
	d.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		d.paths = append(d.paths, r.URL.Path)
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			d.sawAuth = true
		}
		extra, override := slices.Clone(d.extraMap), d.override
		d.mu.Unlock()
		if override != nil && override(w, r) {
			return
		}
		switch {
		case r.URL.Path == "/sitemap.xml":
			base := "http://" + r.Host
			var locs []string
			for _, p := range []string{"/docs/help/", "/docs/help/faq", "/docs/help/connect-channels", "/docs/product/billing", "/docs/api/webhooks", "/blog/post", "/"} {
				locs = append(locs, base+p)
			}
			locs = append(locs, extra...)
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
			for _, l := range locs {
				fmt.Fprintf(w, "<url><loc>%s</loc></url>", l)
			}
			fmt.Fprint(w, `</urlset>`)
		case r.URL.Path == "/docs/help":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, docPage("Help", `<p>Short guides.</p>`))
		case d.pages[r.URL.Path] != "":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, d.pages[r.URL.Path])
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(d.Close)
	return d
}

func (d *fakeDocs) requested() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.paths)
}

type helpSearchResult struct {
	Results []struct {
		Title, URL, Section, Snippet string
	}
	Note         string
	PagesNotRead int
}

func TestHelpToolsAreOfferedToEveryKeyAsOpenWorldReads(t *testing.T) {
	for _, opts := range []Options{{}, {ReadOnly: true}, {Scopes: []string{"chat:read"}}} {
		h := newHarness(t, opts)
		res, err := h.session.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, tool := range res.Tools {
			if tool.Name != "search_erghi_help" && tool.Name != "read_erghi_help_page" {
				if tool.Annotations != nil && tool.Annotations.OpenWorldHint != nil && *tool.Annotations.OpenWorldHint {
					t.Errorf("%s claims to reach the open web", tool.Name)
				}
				continue
			}
			found++
			a := tool.Annotations
			if a == nil || !a.ReadOnlyHint || a.OpenWorldHint == nil || !*a.OpenWorldHint || a.DestructiveHint == nil || *a.DestructiveHint {
				t.Errorf("%s annotations = %+v, want read-only, open-world, not destructive", tool.Name, a)
			}
		}
		if found != 2 {
			t.Errorf("opts %+v: offered %d help tools, want 2", opts, found)
		}
	}
}

func TestSearchErghiHelp(t *testing.T) {
	docs := newFakeDocs(t)
	h := newHarness(t, Options{HelpDocsURL: docs.URL})

	res, text := h.call(t, "search_erghi_help", map[string]any{"query": "How do I connect WhatsApp?"})
	if res.IsError {
		t.Fatalf("search failed: %s", text)
	}
	var out helpSearchResult
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, text)
	}
	if len(out.Results) == 0 || out.Results[0].URL != docs.URL+"/docs/help/connect-channels" {
		t.Fatalf("first result = %+v, want the channels guide", out.Results)
	}
	if out.Results[0].Section != "help" || !strings.Contains(out.Results[0].Snippet, "WhatsApp") {
		t.Errorf("result = %+v", out.Results[0])
	}
	for _, r := range out.Results {
		if r.Section == "developers" {
			t.Errorf("default search returned a developer page: %s", r.URL)
		}
	}

	// The developer section is opt-in.
	_, text = h.call(t, "search_erghi_help", map[string]any{"query": "webhook secret", "section": "developers"})
	out = helpSearchResult{}
	_ = json.Unmarshal([]byte(text), &out)
	if len(out.Results) != 1 || out.Results[0].URL != docs.URL+"/docs/api/webhooks" {
		t.Errorf("developers search = %s", text)
	}

	// Nothing matches: an empty list and a hint, not an error.
	res, text = h.call(t, "search_erghi_help", map[string]any{"query": "zzzqqq"})
	if res.IsError || !strings.Contains(text, `"results": []`) {
		t.Errorf("no-match search = %s", text)
	}

	for _, p := range docs.requested() {
		if p != "/sitemap.xml" && !strings.HasPrefix(p, "/docs/") {
			t.Errorf("fetched a non-docs path from the sitemap: %s", p)
		}
	}
	if docs.sawAuth {
		t.Error("a credential header was sent to the docs site")
	}
	if calls := h.recorded(); len(calls) != 0 {
		t.Errorf("help search called the Erghi API: %v", calls)
	}
}

func TestSearchErghiHelpIgnoresOffHostSitemapEntries(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("off-host sitemap entry was fetched: %s", r.URL)
	}))
	defer other.Close()
	docs := newFakeDocs(t)
	docs.set([]string{other.URL + "/docs/help/evil", "https://evil.example/docs/help/evil"}, nil)
	h := newHarness(t, Options{HelpDocsURL: docs.URL})
	if res, text := h.call(t, "search_erghi_help", map[string]any{"query": "evil card", "section": "all"}); res.IsError {
		t.Fatalf("search failed: %s", text)
	} else if strings.Contains(text, "/docs/help/evil") {
		t.Errorf("off-host page in results: %s", text)
	}
}

func TestSearchErghiHelpValidatesInput(t *testing.T) {
	docs := newFakeDocs(t)
	h := newHarness(t, Options{HelpDocsURL: docs.URL})
	for name, args := range map[string]map[string]any{
		"empty query":   {"query": "  "},
		"one letter":    {"query": "a"},
		"long query":    {"query": strings.Repeat("x", 201)},
		"bad section":   {"query": "billing", "section": "secrets"},
		"limit too big": {"query": "billing", "limit": 11},
		"limit too low": {"query": "billing", "limit": -1},
	} {
		if res, _ := h.call(t, "search_erghi_help", args); !res.IsError {
			t.Errorf("%s: accepted", name)
		}
	}
	if got := docs.requested(); len(got) != 0 {
		t.Errorf("invalid searches reached the docs site: %v", got)
	}
}

func TestReadErghiHelpPage(t *testing.T) {
	docs := newFakeDocs(t)
	h := newHarness(t, Options{HelpDocsURL: docs.URL})

	for _, ref := range []string{"help/faq", "/docs/help/faq", docs.URL + "/docs/help/faq#top", "help/faq/"} {
		res, text := h.call(t, "read_erghi_help_page", map[string]any{"page": ref})
		if res.IsError {
			t.Fatalf("%s: %s", ref, text)
		}
		var out struct {
			Title, URL, Section, Text string
			Truncated                 bool
		}
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		if out.Title != "Questions and answers" || out.URL != docs.URL+"/docs/help/faq" || out.Section != "help" || out.Truncated {
			t.Errorf("%s: %+v", ref, out)
		}
		for _, want := range []string{"**Do I need a card to sign up?**", "[Put the chat on your website](" + docs.URL + "/docs/help/connect-your-widget)", "support@erghi.ai"} {
			if !strings.Contains(out.Text, want) {
				t.Errorf("%s: text lacks %q:\n%s", ref, want, out.Text)
			}
		}
		for _, unwanted := range []string{"not text", "Copyright", "Next", "<", "mailto:"} {
			if strings.Contains(out.Text, unwanted) {
				t.Errorf("%s: text has %q:\n%s", ref, unwanted, out.Text)
			}
		}
	}

	before := len(docs.requested())
	for _, ref := range []string{"", "https://evil.example/docs/help/faq", "../../etc/passwd", "/blog/post", "docs/help/faq<script>", "help/../../admin", "help/faq%2F..%2F"} {
		if res, _ := h.call(t, "read_erghi_help_page", map[string]any{"page": ref}); !res.IsError {
			t.Errorf("%q: accepted", ref)
		}
	}
	if got := docs.requested(); len(got) != before {
		t.Errorf("refused pages reached the docs site: %v", got[before:])
	}

	if res, text := h.call(t, "read_erghi_help_page", map[string]any{"page": "help/missing"}); !res.IsError || !strings.Contains(text, "no such page") {
		t.Errorf("missing page = %s", text)
	}
}

func TestHelpDocsRefuseRedirectsOffHostAndBigPages(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("redirect was followed to %s", r.URL)
	}))
	defer other.Close()
	docs := newFakeDocs(t)
	docs.set(nil, func(w http.ResponseWriter, r *http.Request) bool {
		switch r.URL.Path {
		case "/docs/help/moved":
			http.Redirect(w, r, other.URL+"/docs/help/faq", http.StatusFound)
		case "/docs/help/huge":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(strings.Repeat("a", helpPageMaxBytes+10)))
		default:
			return false
		}
		return true
	})
	h := newHarness(t, Options{HelpDocsURL: docs.URL})
	if res, text := h.call(t, "read_erghi_help_page", map[string]any{"page": "help/moved"}); !res.IsError || !strings.Contains(text, "another host") {
		t.Errorf("off-host redirect = %s", text)
	}
	if res, text := h.call(t, "read_erghi_help_page", map[string]any{"page": "help/huge"}); !res.IsError || !strings.Contains(text, "larger than") {
		t.Errorf("huge page = %s", text)
	}
}

func TestNewHelpDocsRefusesPlainHTTP(t *testing.T) {
	if _, err := newHelpDocs("http://docs.erghi.ai"); err == nil {
		t.Error("plain http accepted for a non-loopback host")
	}
	d, err := newHelpDocs("")
	if err != nil || d.base.String() != defaultHelpDocsURL {
		t.Errorf("default = %v, %v", d, err)
	}
}

func TestExtractDocText(t *testing.T) {
	base, _ := url.Parse("https://docs.erghi.ai")
	title, text := extractDocText(docPage("Teach the assistant",
		`<h2 id=a>Add a page<a href=#a class="hash-link">&#8203;</a></h2><p>Use <code>add_faq</code> &amp; test it.</p>`+
			`<table><tr><th>Plan<th>Docs<tr><td>Starter<td>50</table><p><a href="https://erghi.ai/pricing">Pricing</a></p>`), base)
	if title != "Teach the assistant" {
		t.Errorf("title = %q", title)
	}
	for _, want := range []string{"# Teach the assistant", "## Add a page", "Use `add_faq` & test it.", "| Starter | 50", "[Pricing](https://erghi.ai/pricing)"} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\u200b") || strings.Contains(text, "Direct link") {
		t.Errorf("hash link kept:\n%s", text)
	}
}

func TestDisconnectSocialConnection(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want bool
	}{
		{Options{Scopes: []string{"configure_ai"}}, true},
		{Options{Scopes: []string{"moderate_social"}}, false},
		{Options{Scopes: []string{"configure_ai"}, ReadOnly: true}, false},
	} {
		if got := slices.Contains(newHarness(t, tc.opts).toolNames(t), "disconnect_social_connection"); got != tc.want {
			t.Errorf("%+v: offered = %v", tc.opts, got)
		}
	}

	h := newHarness(t, Options{Scopes: []string{"configure_ai"}})
	for name, args := range map[string]map[string]any{
		"no confirm": {"connectionId": uuidA},
		"bad id":     {"connectionId": "../billing", "confirm": true},
	} {
		if res, _ := h.call(t, "disconnect_social_connection", args); !res.IsError {
			t.Errorf("%s: accepted", name)
		}
	}
	if calls := h.recorded(); len(calls) != 0 {
		t.Fatalf("refused calls sent requests: %v", calls)
	}
	if res, text := h.call(t, "disconnect_social_connection", map[string]any{"connectionId": uuidA, "confirm": true}); res.IsError {
		t.Fatalf("disconnect failed: %s", text)
	}
	calls := h.recorded()
	if len(calls) != 1 || calls[0].method != "DELETE" || calls[0].path != "/api/v1/channels/meta/connections/"+uuidA {
		t.Errorf("calls = %v", calls)
	}
}
