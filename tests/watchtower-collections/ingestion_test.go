package acceptance

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	collections "github.com/razzie-cloud/collections/tests/ingestfixture"
	"github.com/razzie-cloud/watchtower/tests/browser"
	watchtower "github.com/razzie-cloud/watchtower/tests/ingestfixture"
)

func TestCrossAppIngestion(t *testing.T) {
	if os.Getenv("CHROMIUM_EXECUTABLE_PATH") == "" {
		t.Skip("set CHROMIUM_EXECUTABLE_PATH")
	}
	owner := uuid.New()
	c := collections.New(t, owner)
	w := watchtower.New(t, owner)
	c.Start(t, w.Public.URL)
	w.Start(t, c.Public.URL, c.Private.URL)
	c.CreatePrices(t)
	w.CreateMonitor(t)
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, language := range []string{"en", "hu"} {
		for _, theme := range []string{"light", "dark"} {
			t.Run(language+"-"+theme, func(t *testing.T) {
				b := browser.Start(func(req browser.Request) browser.Response {
					if !strings.HasPrefix(req.URL, w.Public.URL+"/") && !strings.HasPrefix(req.URL, c.Public.URL+"/") {
						t.Error("unexpected browser destination")
						return browser.Response{Status: 403}
					}
					r, e := http.NewRequest(req.Method, req.URL, strings.NewReader(req.PostData))
					if e != nil {
						t.Error(e)
						return browser.Response{Status: 500}
					}
					for k, v := range req.Headers {
						r.Header.Set(k, v)
					}
					r.Header.Set("Accept-Language", language)
					res, e := client.Do(r)
					if e != nil {
						t.Error(e)
						return browser.Response{Status: 500}
					}
					defer res.Body.Close()
					raw, _ := io.ReadAll(res.Body)
					headers := map[string]string{}
					for k, v := range res.Header {
						if len(v) > 0 && k != "Content-Type" {
							headers[k] = v[0]
						}
					}
					return browser.Response{Status: res.StatusCode, Type: res.Header.Get("Content-Type"), Body: raw, Headers: headers}
				})
				defer b.Close()
				defer func() {
					if value := recover(); value != nil {
						t.Log("browser body", string(b.Eval("document.body?.textContent?.slice(0,400)")))
						b.AssertNoErrors()
						panic(value)
					}
				}()
				b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
				b.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.cspErrors=[];addEventListener('securitypolicyviolation',e=>cspErrors.push(e.violatedDirective));`})
				monitor := w.Public.URL + "/monitors/" + w.Monitor.String()
				b.Navigate(monitor)
				b.Run(`await wait(()=>document.querySelector('[data-ready=yes]'));`)
				// Pair once, then inspect the same durable connection in all languages/themes.
				if language == "en" && theme == "light" {
					b.Eval(`document.querySelector('[data-connect]').click()`)
					waitForPage(t, b, c.Public.URL+"/connections/new")
					b.Run(`await wait(()=>document.querySelector('.connection-approval'));
      assert(location.hash==='','approval fragment not erased');assert(!document.documentElement.outerHTML.includes('code='),'code in markup');
      const target=el('.connection-approval > label select');target.value='` + c.Collection + `';target.dispatchEvent(new Event('change'));
      await wait(()=>document.querySelectorAll('.connection-approval fieldset').length===3);
      const boxes=[...document.querySelectorAll('.connection-approval fieldset')];
      for(const [i,source,key]of [[0,'key','price'],[1,'key','currency'],[2,'observed_at','']]){const select=boxes[i].querySelector('select');select.value=source;select.dispatchEvent(new Event('change'));boxes[i].querySelector('input').value=key;}`)
					for _, width := range []int{320, 390, 768, 1440} {
						b.Viewport(width, 1000)
						geometry(t, b)
						capture(t, b, fmt.Sprintf("approval-%s-%s-%d", language, theme, width))
					}
					b.Eval(`document.querySelector('.connection-approval button[type=submit]').click()`)
					waitForPage(t, b, w.Public.URL+"/connections/collections/callback")
					b.Run(`await wait(()=>location.pathname.startsWith('/monitors/')&&document.querySelector('[data-connection-action=disconnect]'));
      assert(location.hash==='','callback fragment not erased');assert(!document.documentElement.outerHTML.includes('secret'),'credential in browser DTO');`)
					// Expired assertions fail browser work; fresh requests reuse the durable grant.
					w.Signer.Offset.Store(int64(-2 * time.Minute))
					res, e := client.Get(monitor)
					if e != nil {
						t.Fatal(e)
					}
					res.Body.Close()
					if res.StatusCode != 401 {
						t.Fatal("expired assertion accepted", res.StatusCode)
					}
					w.Signer.Offset.Store(0)
					b.Run(`el('[data-action=runs]').click();await wait(()=>location.pathname.includes('/runs/')&&document.querySelector('.delivery-result'));assert(el('.delivery-result').textContent.includes('Record appended'),'first append');`)
					assertRows(t, c, 1)
					// The second append commits, loses its response, and retries on another store.
					if _, e := w.Store.DB().Exec(`DELETE FROM fetch_limits; DELETE FROM source_starts`); e != nil {
						t.Fatal(e)
					}
					c.DropReply.Store(true)
					b.Navigate(monitor)
					b.Run(`await wait(()=>document.querySelector('[data-ready=yes]'));el('[data-action=runs]').click();await wait(()=>document.querySelector('[data-retry-delivery]'));`)
					assertRows(t, c, 2)
					if _, e := w.Store.DB().Exec(`UPDATE collection_deliveries SET last_attempt=clock_timestamp()-interval '25 hours' WHERE payload IS NOT NULL`); e != nil {
						t.Fatal(e)
					}
					b.Run(`el('[data-retry-delivery]').click();await wait(()=>!document.querySelector('[data-retry-delivery]')&&el('.delivery-result').textContent.includes('Record appended'));`)
					assertRows(t, c, 2)
					if w.Source.Calls.Load() != 2 {
						t.Fatal("retry fetched source")
					}
				}
				for _, width := range []int{320, 390, 768, 1440} {
					b.Viewport(width, 1000)
					b.Navigate(monitor)
					b.Run(`await wait(()=>document.querySelector('[data-ready=yes]'));`)
					geometry(t, b)
					capture(t, b, fmt.Sprintf("monitor-%s-%s-%d", language, theme, width))
					b.Navigate(c.Public.URL + "/connections")
					b.Run(`await wait(()=>document.querySelector('.connection-panel'));`)
					geometry(t, b)
					capture(t, b, fmt.Sprintf("connections-%s-%s-%d", language, theme, width))
				}

				// Review form in every language/theme without creating a grant.
				hints := url.Values{"client": {"watchtower"}, "state": {strings.Repeat("A", 43)}, "challenge": {strings.Repeat("A", 43)}, "monitor": {w.Monitor.String()}, "version": {"1"}, "name": {"Fixture price"}, "trigger": {"every"}}
				b.Call("Page.navigate", map[string]any{"url": c.Public.URL + "/connections/new#" + hints.Encode()})
				waitForPage(t, b, c.Public.URL+"/connections/new")
				b.Run(`await wait(()=>document.querySelector('.connection-approval'));assert(location.hash==='','fragment retained');
                  const target=el('.connection-approval > label select');target.value='` + c.Collection + `';target.dispatchEvent(new Event('change',{bubbles:true}));
                  await wait(()=>document.querySelectorAll('.connection-approval fieldset').length===3);
                  const boxes=[...document.querySelectorAll('.connection-approval fieldset')];
                  for(const [i,source,key]of [[0,'key','price'],[1,'key','currency'],[2,'observed_at','']]){const select=boxes[i].querySelector('select');select.value=source;select.dispatchEvent(new Event('change',{bubbles:true}));boxes[i].querySelector('input').value=key;}`)
				for _, width := range []int{320, 390, 768, 1440} {
					b.Viewport(width, 1000)
					geometry(t, b)
					capture(t, b, fmt.Sprintf("approval-%s-%s-%d", language, theme, width))
				}
				b.Run(`window.confirm=()=>false;el('.connection-approval a').click();await frame();assert(document.querySelector('.connection-approval'),'cancel lost a draft');window.confirm=()=>true;`)
				b.Eval(`document.querySelector('.connection-approval a').click()`)
				waitForPage(t, b, c.Public.URL+"/collections")
				b.Navigate(c.Public.URL + "/connections/new")
				b.Run(`await wait(()=>document.body.dataset.ready==='true');assert(!document.querySelector('.connection-approval'),'refresh reused a handoff');`)
				b.AssertNoErrors()
			})
		}
	}
	// The private listener denies an unauthenticated internal caller.
	req := httptest.NewRequest("POST", c.Private.URL+"/v1/ingest/append", strings.NewReader(`{}`))
	req.RequestURI = ""
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal(res.StatusCode)
	}
}
func assertRows(t *testing.T, c *collections.Fixture, want int) {
	t.Helper()
	var n int
	if e := c.Store.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM records WHERE owner=$1`, c.Owner).Scan(&n); e != nil || n != want {
		t.Fatal("rows", n, e)
	}
	var value string
	if e := c.Store.DB().QueryRowContext(t.Context(), `SELECT data->>$2 FROM records WHERE owner=$1 LIMIT 1`, c.Owner, c.Fields[0]).Scan(&value); e != nil || value != "42.75" {
		t.Fatal(value, e)
	}
}
func geometry(t *testing.T, b *browser.Browser) {
	t.Helper()
	b.Run(`assert(document.documentElement.scrollWidth<=innerWidth,'page overflow');assert(cspErrors.length===0,'CSP');
 const connections=document.querySelector('.sidebar a[href="/connections"]'),links=[...document.querySelectorAll('.sidebar a')];if(connections){assert(links.at(-1)===connections,'Connections is the last sidebar destination');const visible=[...document.querySelectorAll('.sidebar nav')].filter(n=>n.getClientRects().length);assert(connections.getBoundingClientRect().top>=visible.at(-2).getBoundingClientRect().bottom,'Connections below Views');}
 const inputs=[...document.querySelectorAll('.connection-approval fieldset select,.connection-approval fieldset input')].filter(n=>n.getClientRects().length);if(inputs.length)assert(Math.max(...inputs.map(n=>n.getBoundingClientRect().height))-Math.min(...inputs.map(n=>n.getBoundingClientRect().height))<2,'mapping control heights');
 for(const row of document.querySelectorAll('.connection-panel .toolbar,#collection-connection .row')){const controls=[...row.querySelectorAll('button')];if(controls.length>1)assert(Math.max(...controls.map(n=>n.getBoundingClientRect().height))-Math.min(...controls.map(n=>n.getBoundingClientRect().height))<2,'action control heights');}
 const icon=document.querySelector('.identity svg'),text=document.querySelector('.account-link strong');if(icon&&text){const a=icon.getBoundingClientRect(),b=text.getBoundingClientRect();assert(Math.abs(a.y+a.height/2-b.y-b.height/2)<4,'visible account alignment');}`)
}
func capture(t *testing.T, b *browser.Browser, name string) {
	t.Helper()
	dir := os.Getenv("INGEST_SCREENSHOTS")
	if dir == "" {
		return
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	var result struct{ Data string }
	if e := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png", "captureBeyondViewport": true}), &result); e != nil {
		t.Fatal(e)
	}
	raw, e := base64.StdEncoding.DecodeString(result.Data)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, name+".png"), raw, 0600); e != nil {
		t.Fatal(e)
	}
}

func waitForPage(t *testing.T, b *browser.Browser, prefix string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		var tree struct {
			FrameTree struct {
				Frame struct {
					URL string `json:"url"`
				} `json:"frame"`
			} `json:"frameTree"`
		}
		if e := json.Unmarshal(b.Call("Page.getFrameTree", nil), &tree); e != nil {
			t.Fatal(e)
		}
		if strings.HasPrefix(tree.FrameTree.Frame.URL, prefix) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("navigation did not arrive")
}
