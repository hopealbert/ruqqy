package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"

	"github.com/hopealbert/ruqqiacademy/shared/apierr"
)

// proxyTo returns a handler that forwards the request to the given
// upstream base URL (e.g. http://localhost:8081), preserving the path
// and query string and propagating X-Request-Id.
//
// The services are not built yet in Phase 0, so in practice the
// upstream is unreachable: a transport failure answers 501
// NOT_IMPLEMENTED with the standard error envelope instead of leaking
// a dial error to the client. Once a service exists and is reachable,
// its own response (including its own status code) is passed through.
func proxyTo(upstream string) gin.HandlerFunc {
	target, err := url.Parse(upstream)
	if err != nil || target.Host == "" {
		return func(c *gin.Context) {
			apierr.WriteError(c.Writer, apierr.CodeNotImplemented, "service not available", http.StatusNotImplemented, nil)
		}
	}

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			apierr.WriteError(w, apierr.CodeNotImplemented, "service not available", http.StatusNotImplemented, nil)
		},
	}

	return func(c *gin.Context) {
		c.Request.Header.Set("X-Request-Id", c.GetString("request_id"))
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
