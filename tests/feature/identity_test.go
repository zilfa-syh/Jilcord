package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestIdentityRegistrationAndVerification(t *testing.T) {
	client := tests.New(t)
	mails := mailtest.New(client)
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
	client.Post("/register", url.Values{
		"username": {"Raka_1"}, "name": {"Raka"}, "email": {"Raka@example.org"},
		"password": {"safe-example"}, "password_confirmation": {"safe-example"},
	}).AssertRedirect("/app").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"username": "raka_1", "email": "raka@example.org", "email_verified_at": nil})
	sent := mails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/verify-email").AssertOK().AssertInertia("Auth/VerifyEmail")
	client.Get(link.Path).AssertForbidden()
	client.Get(link.RequestURI()).AssertRedirect("/profile")
	client.Get("/verify-email").AssertRedirect("/app")
	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/profile").AssertRedirect("/login")
}

func TestIdentityRegistrationRejectsDuplicateAndInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/register", url.Values{"name": {"Raka"}, "username": {"bad username"}, "email": {strings.ToUpper(user.Email)}, "password": {"1234"}}).AssertInvalid("email", "password", "username").AssertGuest()
}

func TestIdentityLoginAndProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email").AssertGuest()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).AssertRedirect("/app").AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
	client.Get("/profile").AssertOK().AssertInertia("Auth/Profile")
	client.Post("/profile", url.Values{"username": {"Raka"}, "name": {"Raka"}, "bio": {"Hello"}, "email": {"other@example.org"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "username": "raka", "bio": "Hello", "email": user.Email})
	client.Post("/profile", url.Values{"username": {"Raka"}, "name": {"Raka"}, "bio": {""}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "bio": nil})
}

func TestIdentityPasswordReset(t *testing.T) {
	client := tests.New(t)
	mails := mailtest.New(client)
	user := client.Create(factories.User)
	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
	client.Post("/forgot-password", url.Values{"email": {"missing@example.org"}}).AssertRedirect("/forgot-password")
	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	sent := mails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword")
	form := url.Values{"token": {strings.TrimPrefix(link.Path, "/reset-password/")}, "email": {user.Email}, "password": {"new-password"}, "password_confirmation": {"new-password"}}
	client.Post("/reset-password", form).AssertRedirect("/login")
	client.Post("/reset-password", form).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertRedirect("/app").AssertAuthenticatedAs(&user)
}

func TestIdentityLoginThrottlesRepeatedFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"incorrect"}}).
			AssertInvalid("email").AssertGuest()
	}
	client.Post("/login", url.Values{"email": {strings.ToUpper(user.Email)}, "password": {"password"}}).
		AssertInvalid("email").AssertGuest()
}

func TestIdentityProfileRejectsOccupiedUsername(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	client.ActingAs(&first).Post("/profile", url.Values{
		"username": {"mira"}, "name": {"Mira"},
	}).AssertRedirect("/profile")
	client.ActingAs(&second).Post("/profile", url.Values{
		"username": {"MIRA"}, "name": {"Other"},
	}).AssertInvalid("username")
	client.AssertDatabaseHas("users", db.Values{"id": second.ID, "username": second.Username})
}
