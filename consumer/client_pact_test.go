package consumer_test

import (
	"fmt"
	"testing"

	consumer "gopact/consumer"

	pactconsumer "github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/pact-foundation/pact-go/v2/matchers"
)

// TestConsumerPact defines the interactions the consumer expects from the provider.
// Running this test generates ../pacts/UserConsumer-UserProvider.json which the
// provider test suite verifies against the real server.
func TestConsumerPact(t *testing.T) {
	mockProvider, err := pactconsumer.NewV2Pact(pactconsumer.MockHTTPProviderConfig{
		Consumer: "UserConsumer",
		Provider: "UserProvider",
		PactDir:  "../pacts",
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("get existing user by ID", func(t *testing.T) {
		err := mockProvider.
			AddInteraction().
			Given("user 1 exists").
			UponReceiving("a request for user 1").
			WithRequest("GET", "/users/1").
			WillRespondWith(200, func(b *pactconsumer.V2ResponseBuilder) {
				b.JSONBody(matchers.MapMatcher{
					"id":   matchers.Integer(1),
					"name": matchers.String("Alice"),
					"role": matchers.String("admin"),
				})
			}).
			ExecuteTest(t, func(config pactconsumer.MockServerConfig) error {
				client := consumer.NewUserClient(fmt.Sprintf("http://%s:%d", config.Host, config.Port))
				user, err := client.GetUser(1)
				if err != nil {
					return err
				}
				if user.ID != 1 {
					return fmt.Errorf("expected ID 1, got %d", user.ID)
				}
				if user.Name == "" {
					return fmt.Errorf("expected non-empty name")
				}
				return nil
			})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("get unknown user returns 404", func(t *testing.T) {
		err := mockProvider.
			AddInteraction().
			Given("user 99 does not exist").
			UponReceiving("a request for a missing user").
			WithRequest("GET", "/users/99").
			WillRespondWith(404, func(b *pactconsumer.V2ResponseBuilder) {
				b.JSONBody(matchers.MapMatcher{
					"error": matchers.String("user not found"),
				})
			}).
			ExecuteTest(t, func(config pactconsumer.MockServerConfig) error {
				client := consumer.NewUserClient(fmt.Sprintf("http://%s:%d", config.Host, config.Port))
				_, err := client.GetUser(99)
				if err == nil {
					return fmt.Errorf("expected error for missing user")
				}
				return nil
			})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("get all users", func(t *testing.T) {
		err := mockProvider.
			AddInteraction().
			Given("users exist").
			UponReceiving("a request for all users").
			WithRequest("GET", "/users").
			WillRespondWith(200, func(b *pactconsumer.V2ResponseBuilder) {
				b.JSONBody(matchers.ArrayMinLike(matchers.MapMatcher{
					"id":   matchers.Integer(1),
					"name": matchers.String("Alice"),
					"role": matchers.String("admin"),
				}, 1))
			}).
			ExecuteTest(t, func(config pactconsumer.MockServerConfig) error {
				client := consumer.NewUserClient(fmt.Sprintf("http://%s:%d", config.Host, config.Port))
				users, err := client.GetUsers()
				if err != nil {
					return err
				}
				if len(users) == 0 {
					return fmt.Errorf("expected at least one user")
				}
				return nil
			})
		if err != nil {
			t.Fatal(err)
		}
	})
}
