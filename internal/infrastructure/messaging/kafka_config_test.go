package messaging

import (
	"context"
	"net"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

// connections are the three the app makes to Kafka.
var connections = map[string]func(KafkaConfig) error{
	"producer": func(cfg KafkaConfig) error {
		p := &KafkaProducer{Log: logger.Nop(), Config: &KafkaProducerConfig{KafkaConfig: cfg}}
		if err := p.Connect(context.Background()); err != nil {
			return err
		}
		return p.Close()
	},
	"consumer": func(cfg KafkaConfig) error {
		c := &KafkaConsumer{
			Log:    logger.Nop(),
			Config: &KafkaConsumerConfig{KafkaConfig: cfg, GroupID: "g"},
		}
		if err := c.Connect(context.Background()); err != nil {
			return err
		}
		return c.Close()
	},
	"replay": func(cfg KafkaConfig) error {
		p := &KafkaProducer{Log: logger.Nop(), Config: &KafkaProducerConfig{KafkaConfig: cfg}}
		return p.ReplayDeadLetters(context.Background(), nil, nil)
	},
}

// loginsOf connects to a Kafka that asks no one to log in but lets anyone, and
// returns what it was sent to log in.
func loginsOf(t *testing.T, connect func(KafkaConfig) error, username, password string) []string {
	t.Helper()
	broker := sarama.NewMockBroker(t, 1)
	defer broker.Close()
	broker.SetHandlerByMap(map[string]sarama.MockResponse{
		// lists none of its APIs: Sarama calls no API a list leaves out
		"ApiVersionsRequest": sarama.NewMockApiVersionsResponse(t).SetApiKeys(nil),
		"SaslHandshakeRequest": sarama.NewMockSaslHandshakeResponse(t).
			SetEnabledMechanisms([]string{"PLAIN"}),
		"SaslAuthenticateRequest": sarama.NewMockSaslAuthenticateResponse(t),
		"MetadataRequest": sarama.NewMockMetadataResponse(t).
			SetBroker(broker.Addr(), broker.BrokerID()),
		"InitProducerIDRequest": sarama.NewMockInitProducerIDResponse(t),
	})

	if err := connect(KafkaConfig{
		Address: "127.0.0.1", Port: int(broker.Port()), Username: username, Password: password,
	}); err != nil {
		t.Fatalf("connect returned error %v", err)
	}

	var logins []string
	for _, rr := range broker.History() {
		if login, ok := rr.Request.(*sarama.SaslAuthenticateRequest); ok {
			logins = append(logins, string(login.SaslAuthBytes))
		}
	}
	return logins
}

func TestEveryConnectionLogsInWithTheUsernameAndPassword(t *testing.T) {
	t.Parallel()
	for name, connect := range connections {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			logins := loginsOf(t, connect, "app", " s3cret ")

			if len(logins) == 0 {
				t.Error("did not log in")
			}
			for _, login := range logins {
				if want := "\x00app\x00 s3cret "; login != want {
					t.Errorf("logged in with %q, want %q", login, want)
				}
			}
		})
	}
}

func TestNoConnectionLogsInWithoutAUsername(t *testing.T) {
	t.Parallel()
	for name, connect := range connections {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if logins := loginsOf(t, connect, "", ""); len(logins) > 0 {
				t.Errorf("logged in with %q", logins)
			}
		})
	}
}

func TestEveryConnectionIsEncryptedWithSSL(t *testing.T) {
	t.Parallel()
	const tlsHandshake = 22 // the first byte of an encrypted connection
	for name, connect := range connections {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			broker, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = broker.Close() }()
			got := make(chan byte, 1)
			go func() { // hangs up on everyone, after the first byte
				for {
					conn, acceptErr := broker.Accept()
					if acceptErr != nil {
						return
					}
					first := make([]byte, 1)
					_, _ = conn.Read(first)
					select {
					case got <- first[0]:
					default:
					}
					_ = conn.Close()
				}
			}()

			err = connect(KafkaConfig{
				Address: "127.0.0.1", Port: broker.Addr().(*net.TCPAddr).Port, SSL: true,
			})

			if err == nil {
				t.Error("connected to a broker that hangs up")
			}
			select {
			case first := <-got:
				if first != tlsHandshake {
					t.Errorf("the connection starts with byte %d, want %d", first, tlsHandshake)
				}
			default:
				t.Error("sent nothing")
			}
		})
	}
}
