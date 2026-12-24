package feature_test

import (
	"app/tests"
	"testing"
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
