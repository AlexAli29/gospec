// Package observe collects opt-in HTTP metadata in trusted integration tests.
package observe

import (
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/felixge/httpsnoop"
)

type Event struct {
	Method, Pattern string
	Status          int
}
type Inventory struct {
	mu     sync.Mutex
	events []Event
}

// Handler accepts a registered template, never a request URL.
func (i *Inventory) Handler(pattern string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := 0
		commit := func(code int) {
			if status == 0 && (code >= 200 || code == 101) {
				status = code
			}
		}
		hooked := httpsnoop.Wrap(w, httpsnoop.Hooks{
			WriteHeader: func(next httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
				return func(n int) { commit(n); next(n) }
			},
			Flush: func(next httpsnoop.FlushFunc) httpsnoop.FlushFunc { return func() { commit(200); next() } },
		})
		method := r.Method
		m := httpsnoop.CaptureMetrics(h, hooked, r)
		if status == 0 || m.Code == 200 && status != 101 {
			status = m.Code
		}
		i.mu.Lock()
		defer i.mu.Unlock()
		i.events = append(i.events, Event{method, pattern, status})
	})
}
func (i *Inventory) Events() []Event { i.mu.Lock(); defer i.mu.Unlock(); return slices.Clone(i.events) }

type Delta struct{ Missed, Extra, Uncalled []string }

func (i *Inventory) Compare(registered, static []string) Delta {
	var d Delta
	called := map[string]bool{}
	for _, v := range i.Events() {
		called[strings.ToUpper(v.Method)+" "+v.Pattern] = true
	}
	for _, k := range registered {
		if !slices.Contains(static, k) {
			d.Missed = append(d.Missed, k)
		}
		if !called[k] {
			d.Uncalled = append(d.Uncalled, k)
		}
	}
	for _, k := range static {
		if !slices.Contains(registered, k) {
			d.Extra = append(d.Extra, k)
		}
	}
	return d
}
