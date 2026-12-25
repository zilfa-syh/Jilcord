package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestGuestEntry(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestLoginRedirectUsesForwardedOriginFromLocalProxy(t *testing.T) {
	client := tests.New(t).WithIP("127.0.0.1").WithHeader("X-Forwarded-Host", "preview.example.test").WithHeader("X-Forwarded-Proto", "https")
	client.Get("/app").AssertHeader("Location", "https://preview.example.test/login")
}

func TestDeployedProxyCanForwardThePublicOrigin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "172.30.82.2/32"}))
	client.WithIP("172.30.82.2").WithHeader("X-Forwarded-Host", "chat.example.test").WithHeader("X-Forwarded-Proto", "https").
		Get("/app").AssertHeader("Location", "https://chat.example.test/login")
}
