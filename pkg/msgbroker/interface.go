package msgbroker

type MessageHandler func(string, map[string]interface{}, []byte) error

type Interface interface {
	Connect() error

	SendMessage(string, map[string]interface{}, []byte) error

	CreateTaskListenerQueue(string) error
	StartListener(string, MessageHandler) error
	StopListener(string) error
	IsListenerExisting(string) bool
}
