// Copyright 2026 aborruso. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type portaleFinto func(*http.Request) string

func (f portaleFinto) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/html"}},
		Body:       io.NopCloser(strings.NewReader(f(r))),
		Request:    r,
	}, nil
}

// `url` vale solo nella sessione che lo ha prodotto: chi cita la fonte ha
// bisogno del permalink, che `ddl iter` deve dare senza un secondo comando.
func TestDdlIterDaIlPermalink(t *testing.T) {
	prima := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prima })
	http.DefaultTransport = portaleFinto(func(r *http.Request) string {
		switch {
		case strings.Contains(r.URL.Path, "default.jsp"):
			return "<h3><a>Lista Documenti</a>\n(1)</h3>"
		case strings.Contains(r.URL.Path, "/doc221-"):
			return `<html><body><script>var u = "icaQuery=docno(9479)";</script></body></html>`
		default:
			return `<html><body><ul id="shortListTable"><li class="intestazione">h</li>` +
				`<li href="javascript: showDoc(1)"><div>18</div><div>1153</div><div>16.06.26</div><div><h3>Titolo</h3></div></li>` +
				`</ul><div class="pagination"><span class="pagina_di">Pagina 1 di 1</span></div></body></html>`
		}
	})

	var out bytes.Buffer
	cmd := newNovelDdlIterCmd(&rootFlags{asJSON: true})
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"18", "1153"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Permalink string `json:"permalink"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if want := "https://dati.ars.sicilia.it/icaro/default.jsp?icaDB=221&icaQuery=docno%289479%29"; got.Permalink != want {
		t.Errorf("permalink = %q, atteso %q", got.Permalink, want)
	}
}
