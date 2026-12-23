package web

import (
	"net/http"
	"net/url"
)

// sameOrigin reports whether r was sent by a page on the host it was sent to.
// Browsers send Origin with every POST, so a page on another site can't post
// to this one through its visitors' browsers. It is not a lock against
// scripts, which can send any Origin; rate limits are what bound them. On
// the-gpl.com the server sees Host: the-gpl.com (checked live through /index
// on 2026-12-23), the host in the site's own Origin.
func sameOrigin(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.Host == r.Host
}
