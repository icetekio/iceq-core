package config

import (
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func TestConfigWhenCreateSpecThenMatchValues(t *testing.T) {
	expected := new(Rabbitmq)
	expected.Port = 10001
	expected.User = "fakeuser"
	expected.Pass = "fakepass"
	expected.Vhost = "fakevhost"
	expected.Host = "localhost"

	actual := NewRabbitmq("localhost", "fakeuser", "fakepass", 10001, "fakevhost")
	assert.Equalf(t, *expected, actual, "Wanted %#v but got %#v", expected, actual)
}

func TestConfigWhenLoadFromEnvThenMatchValues(t *testing.T) {
	expected := new(Rabbitmq)
	expected.Port = 10001
	expected.Vhost = "fakevhost"
	expected.Host = "localhost"
	expected.User = "fakeuser"
	expected.Pass = "fakepass"

	os.Setenv("TEST_RABBITMQ_PORT", "10001")
	os.Setenv("TEST_RABBITMQ_VHOST", "fakevhost")
	os.Setenv("TEST_RABBITMQ_HOST", "localhost")
	os.Setenv("TEST_RABBITMQ_USER", "fakeuser")
	os.Setenv("TEST_RABBITMQ_PASS", "fakepass")
	actual, _ := LoadRabbitmq("test")

	assert.Equalf(t, *expected, actual, "Wanted %#v but got %#v", expected, actual)
}

func TestConfigWhenGetUriThenReturnCorrectURI(t *testing.T) {
	expected := "amqp://fakeuser:fakepass@fakehost:10001/fakevhost"
	config := NewRabbitmq("fakehost", "fakeuser", "fakepass", 10001, "fakevhost")
	actual := config.GetUri()

	assert.Equalf(t, expected, config.GetUri(), "Wanted %#v but got %#v", expected, actual)
}
