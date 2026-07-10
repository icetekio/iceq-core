package rabbitmq

import (
	"github.com/icetekio/iceq-core/pkg/msgbroker"
)

type mockRabbitmqBroker struct {
}

func NewMockMessageBroker() *mockRabbitmqBroker {
	return &mockRabbitmqBroker{}
}

func (r *mockRabbitmqBroker) Connect() error {
	return nil
}

func (r *mockRabbitmqBroker) CreateTaskListenerQueue(string) error { return nil }

func (r *mockRabbitmqBroker) StartListener(queue string, msgHandler msgbroker.MessageHandler) error {
	return nil
}

func (r *mockRabbitmqBroker) StopListener(queue string) error {
	return nil
}

func (r *mockRabbitmqBroker) IsListenerExisting(queue string) bool {
	return true
}

func (r *mockRabbitmqBroker) SendMessage(key string, headers map[string]interface{}, body []byte) error {
	return nil
}
