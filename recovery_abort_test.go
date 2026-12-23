package negroni

import (
	"bytes"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Handlers such as httputil.ReverseProxy panic with http.ErrAbortHandler when
// they can't complete a response. The server has to see that panic to close the
// connection, so that the client notices the response is truncated.
func TestRecovery_abortHandler(t *testing.T) {
	logs := &bytes.Buffer{}
	rec := NewRecovery()
	rec.Logger = log.New(logs, "[negroni] ", 0)
	rec.PanicHandlerFunc = func(*PanicInformation) {
		t.Error("PanicHandlerFunc called for http.ErrAbortHandler")
	}

	n := New()
	n.Use(rec)
	n.UseHandler(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		if _, err := res.Write([]byte("partial")); err != nil {
			t.Errorf("write err: %v", err)
		}
		res.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))

	server := httptest.NewServer(n)
	res, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := ioutil.ReadAll(res.Body)
	server.Close() // waits for the handler, before logs is read

	if string(body) != "partial" {
		t.Errorf("expected body %q, got %q", "partial", body)
	}
	if err == nil {
		t.Error("expected an error for the truncated body, got nil")
	}
	if logs.Len() != 0 {
		t.Errorf("expected nothing to be logged, got %q", logs)
	}
}
