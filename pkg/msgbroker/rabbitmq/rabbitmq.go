package rabbitmq

import (
	"github.com/icetekio/iceq-core/pkg/common/message/routingkey"
	"github.com/icetekio/iceq-core/pkg/msgbroker"
	"github.com/icetekio/iceq-core/pkg/msgbroker/config"
	"github.com/icetekio/iceq-core/pkg/msgbroker/errors"
	amqp "github.com/rabbitmq/amqp091-go"
	"log"
	"sync"
	"time"
)

type RabbitmqBroker struct {
	config config.Rabbitmq

	conn  *amqp.Connection
	connM sync.Mutex

	mainChannel  *amqp.Channel
	mainChannelM sync.Mutex

	channels  map[string]*amqp.Channel
	channelsM sync.Mutex
}

func NewMessageBroker(config config.Rabbitmq) *RabbitmqBroker {
	return &RabbitmqBroker{
		config:   config,
		channels: make(map[string]*amqp.Channel),
	}
}

func (r *RabbitmqBroker) Connect() error {
	r.connM.Lock()
	defer r.connM.Unlock()
	r.mainChannelM.Lock()
	defer r.mainChannelM.Unlock()

	conn, err := amqp.Dial(r.config.GetUri())
	if err != nil {
		return err
	}

	r.conn = conn
	connError := r.conn.NotifyClose(make(chan *amqp.Error))

	r.mainChannel, err = r.conn.Channel()
	if err != nil {
		return err
	}

	// Keep alive connection, reconnect if connection error
	go func(connError chan *amqp.Error) {
		select {
		case <-connError:
			for {
				if err := r.Connect(); err == nil {
					log.Println("Reconnect finish successfully")
					return
				}
				log.Println("Reconnect failed sleep 1s before next try")
				time.Sleep(1 * time.Second)
			}
		}
	}(connError)

	return nil
}

func (r *RabbitmqBroker) StartListener(queue string, msgHandler msgbroker.MessageHandler) error {
	channel, err := r.newChannel()
	if err != nil {
		return err
	}

	if err = channel.Qos(1, 0, false); err != nil {
		channel.Close()
		return err
	}

	delivery, err := channel.Consume(
		queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		channel.Close()
		return err
	}

	r.channelsM.Lock()
	r.channels[queue] = channel
	r.channelsM.Unlock()

	go r.channelListener(queue, channel, delivery, msgHandler)

	return nil
}

func (r *RabbitmqBroker) CreateTaskListenerQueue(taskName string) error {
	r.mainChannelM.Lock()
	defer r.mainChannelM.Unlock()

	_, err := r.mainChannel.QueueDeclare(
		taskName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}
	err = r.mainChannel.QueueBind(taskName,
		routingkey.GetEventRun(taskName),
		"iceq",
		false,
		nil)
	if err != nil {
		return err
	}

	err = r.mainChannel.QueueBind(taskName,
		routingkey.GetEventStop(taskName),
		"iceq",
		false,
		nil)
	if err != nil {
		return err
	}

	return nil
}

func (r *RabbitmqBroker) StopListener(queue string) error {
	r.channelsM.Lock()
	defer r.channelsM.Unlock()

	if value, exist := r.channels[queue]; exist {
		delete(r.channels, queue)
		value.Close()
	}

	return nil
}

func (r *RabbitmqBroker) IsListenerExisting(queue string) bool {
	r.channelsM.Lock()
	defer r.channelsM.Unlock()

	_, exist := r.channels[queue]
	return exist
}

func (r *RabbitmqBroker) SendMessage(key string, headers map[string]interface{}, body []byte) error {
	channel, err := r.newChannel()
	if err != nil {
		return err
	}

	err = channel.Publish(
		"iceq",
		key,
		true,
		false,
		amqp.Publishing{
			Headers: headers,
			Body:    body,
		},
	)

	if err != nil {
		channel.Close()
		return err
	}

	return channel.Close()
}

func (r *RabbitmqBroker) channelListener(queue string, channel *amqp.Channel, delivery <-chan amqp.Delivery, msgHandler msgbroker.MessageHandler) {
	channelError := channel.NotifyClose(make(chan *amqp.Error))

	// channel error
	go func(channelError chan *amqp.Error, queue string) {
		select {
		case <-channelError:
			for {
				if !r.IsListenerExisting(queue) {
					return
				}

				if err := r.StartListener(queue, msgHandler); err == nil {
					log.Println("Restart Listener for queue:", queue)
					return
				}
				log.Println("Restart listener failed for queue:", queue)
				time.Sleep(1 * time.Second)
			}
		}
	}(channelError, queue)

	r.handleMessages(delivery, msgHandler)
}

func (r *RabbitmqBroker) handleMessages(delivery <-chan amqp.Delivery, msgHandler msgbroker.MessageHandler) {
	// If connection closes this for will finish automatically
	for msg := range delivery {
		err := msgHandler(msg.RoutingKey, msg.Headers, msg.Body)

		if err == nil {
			msg.Ack(false)
			continue
		}

		switch e := err.(type) {
		case *errors.ConcurrencyLimitError:
			{
				e.Wait()
				msg.Reject(true)
			}
		default:
			// What we should do? send to different queue?
			log.Println("Unknown error from Rabbitmq:", err)
			msg.Reject(false)
		}
	}
}

func (r *RabbitmqBroker) newChannel() (*amqp.Channel, error) {
	r.connM.Lock()
	defer r.connM.Unlock()
	return r.conn.Channel()
}
