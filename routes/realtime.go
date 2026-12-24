package routes

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Only expose the WebSocket handshake, never Reverb's publishing API.
func realtime(route *routing.Router, cfg *config.Config) {
	upstream := cfg.Broadcasting.Connections[cfg.Broadcasting.Connection]
	if upstream.Driver != "reverb" || upstream.Key == "" {
		return
	}
	target, err := url.Parse(upstream.URL)
	if err != nil {
		panic(err)
	}
	proxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		p.Out.Header.Del("Cookie")
		p.Out.Header.Del("Authorization")
	}}
	route.Handle("GET /app/{key}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/"+upstream.Key || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			http.NotFound(w, r)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
}
