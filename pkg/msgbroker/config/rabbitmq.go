package config

import (
	"fmt"
	"github.com/kelseyhightower/envconfig"
)

type Rabbitmq struct {
	Port  int    `default:"5672" split_words:"true" envconfig:"rabbitmq_port"`
	Vhost string `default:""     split_words:"true" envconfig:"rabbitmq_vhost"`
	Host  string `required:"true" split_words:"true" envconfig:"rabbitmq_host" `
	User  string `required:"true" split_words:"true" envconfig:"rabbitmq_user"`
	Pass  string `required:"true" split_words:"true" envconfig:"rabbitmq_pass"`
}

func (c *Rabbitmq) GetUri() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s", c.User, c.Pass, c.Host, c.Port, c.Vhost)
}

func NewRabbitmq(host, user, pass string, port int, vhost string) Rabbitmq {
	c := Rabbitmq{
		Port:  port,
		Vhost: vhost,
		Host:  host,
		User:  user,
		Pass:  pass,
	}
	if vhost == "" {
		c.Vhost = "/"
	}

	return c
}

func LoadRabbitmq(prefix string) (Rabbitmq, error) {
	s := Rabbitmq{}
	err := envconfig.Process(prefix, &s)
	if err != nil {
		return s, err
	}
	return s, nil
}
