package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// signedIn returns a client acting as a new regular user, and that user.
func signedIn(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()

	client := tests.New(t)
	user := client.Create(factories.User)

	return client.ActingAs(&user), user
}

// signedInAdmin returns a client acting as a new administrator.
func signedInAdmin(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	return client.ActingAs(&admin)
}

func credentials(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func TestGuestsAreRedirectedToTheLoginPage(t *testing.T) {
	paths := []string{
		"/products", "/products/create", "/products/1", "/products/1/edit",
		"/posts", "/posts/create", "/posts/1", "/posts/1/edit",
		"/tasks", "/tasks/create", "/tasks/1", "/tasks/1/edit",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t)

			client.Get(path).AssertRedirect("/login")
		})
	}
}

func TestGuestsCannotMutateResources(t *testing.T) {
	client := tests.New(t)

	client.Post("/products", validProduct()).AssertRedirect("/login")
	client.Put("/products/1", validProduct()).AssertRedirect("/login")
	client.Delete("/products/1").AssertRedirect("/login")
	client.Post("/posts", validPost()).AssertRedirect("/login")
	client.Delete("/posts/1").AssertRedirect("/login")
	client.Post("/tasks", validTask("post", 1)).AssertRedirect("/login")
	client.Delete("/tasks/1").AssertRedirect("/login")

	client.AssertDatabaseEmpty("products")
	client.AssertDatabaseEmpty("posts")
	client.AssertDatabaseEmpty("tasks")
}

func TestTheWelcomePageAndHealthCheckStayPublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/up").AssertOK()
}

func TestTheLoginPageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestAUserCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", credentials(user.Email, "password")).
		AssertRedirect("/products").
		AssertAuthenticatedAs(&user)

	client.Get("/products").AssertOK().AssertInertia("Products/Index")
}

func TestLoggingInReturnsTheUserToThePageTheyWanted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/posts").AssertRedirect("/login")

	client.Post("/login", credentials(user.Email, "password")).AssertRedirect("/posts")
}

func TestLoginMatchesTheEmailCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ada@example.com" })

	client.Post("/login", credentials("ADA@Example.com", "password")).
		AssertRedirect("/products").
		AssertAuthenticatedAs(&user)
}

func TestLoginFailsWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", credentials(user.Email, "wrong-password")).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginFailsForAnUnknownEmail(t *testing.T) {
	client := tests.New(t)

	client.From("/login").
		Post("/login", credentials("nobody@example.com", "password")).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginNeedsAnEmailAndAPassword(t *testing.T) {
	client := tests.New(t)

	client.From("/login").
		Post("/login", url.Values{}).
		AssertRedirectBackWithErrors("email", "password").
		AssertGuest()
}

func TestLoginIsThrottledAfterRepeatedFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").
			Post("/login", credentials(user.Email, "wrong-password")).
			AssertInvalidMessage("email", "do not match")
	}

	client.From("/login").
		Post("/login", credentials(user.Email, "password")).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()

	client.Travel(2 * time.Minute)

	client.Post("/login", credentials(user.Email, "password")).
		AssertRedirect("/products").
		AssertAuthenticatedAs(&user)
}

func TestASuccessfulLoginClearsTheFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 4 {
		client.From("/login").Post("/login", credentials(user.Email, "wrong-password")).AssertInvalid("email")
	}
	client.Post("/login", credentials(user.Email, "password")).AssertAuthenticated()
	client.Post("/logout", nil)

	for range 4 {
		client.From("/login").
			Post("/login", credentials(user.Email, "wrong-password")).
			AssertInvalidMessage("email", "do not match")
	}
}

func TestLoginCanRememberTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	form := credentials(user.Email, "password")
	form.Set("remember", "1")

	client.Post("/login", form).AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
}

func TestLoginDoesNotRememberTheUserByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", credentials(user.Email, "password")).AssertCookieMissing("remember_web")
}

func TestLoggedInUsersAreSentAwayFromTheLoginPage(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/login").AssertRedirect("/")
}

func TestAUserCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", credentials(user.Email, "password")).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()

	client.Get("/products").AssertRedirect("/login")
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestTheSharedPropsCarryTheUserWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/products").
		AssertProp("auth.user.id", admin.ID).
		AssertProp("auth.user.name", admin.Name).
		AssertProp("auth.user.email", admin.Email).
		AssertProp("auth.user.is_admin", true).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}

func TestTheSharedUserIsNullForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("auth.user", nil)
	client.Get("/").AssertProp("auth.user", nil)
}
