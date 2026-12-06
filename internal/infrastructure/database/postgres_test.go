package database

import (
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// login is what a client sends Postgres to open a session.
type login struct{ user, database, password string }

// connect runs Connect with cfg against a stand-in Postgres that lets anyone in,
// and returns what it logged in with.
func connect(t *testing.T, cfg PostgresConfig) login {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	logins := make(chan login, 1)
	go serve(l, logins)
	// ends serve when Connect fails before it dials
	t.Cleanup(func() { _ = l.Close() })

	cfg.Host, cfg.Port = "127.0.0.1", l.Addr().(*net.TCPAddr).Port
	p := &Postgres{Log: logger.Nop(), Config: &cfg}
	if err := p.Connect(t.Context()); err != nil {
		t.Fatalf("Connect with user, password, database %q, %q, %q = %v, want no error",
			cfg.User, cfg.Password, cfg.Name, err)
	}
	t.Cleanup(func() { _ = p.DB.Close() })
	return <-logins
}

// serve speaks just enough of the Postgres protocol to take one login on l.
func serve(l net.Listener, logins chan<- login) {
	conn, err := l.Accept()
	_ = l.Close() // a client that tries again must fail, not wait
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	startup, err := readMessage(conn)
	if err != nil {
		return
	}
	// after the 4-byte protocol version: key, value, key, value, each ended by a zero byte
	params := map[string]string{}
	fields := strings.Split(startup[4:], "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		params[fields[i]] = fields[i+1]
	}

	_, _ = io.WriteString(conn, "R\x00\x00\x00\x08\x00\x00\x00\x03") // send your password in clear
	_, _ = io.CopyN(io.Discard, conn, 1)                             // the message type, p
	password, err := readMessage(conn)
	if err != nil {
		return
	}
	logins <- login{params["user"], params["database"], strings.TrimSuffix(password, "\x00")}

	_, _ = io.WriteString(conn, "R\x00\x00\x00\x08\x00\x00\x00\x00"+ // you are in
		"Z\x00\x00\x00\x05I"+ // ready for the ping
		"I\x00\x00\x00\x04Z\x00\x00\x00\x05I") // the answer to the ping
	_, _ = io.Copy(io.Discard, conn) // until the client closes
}

// readMessage reads a message whose first 4 bytes are its size, themselves included.
func readMessage(r io.Reader) (string, error) {
	var size uint32
	if err := binary.Read(r, binary.BigEndian, &size); err != nil {
		return "", err
	}
	body := make([]byte, size-4)
	_, err := io.ReadFull(r, body)
	return string(body), err
}

func TestConnectLogsInWithTheConfiguredValuesWhateverTheyHold(t *testing.T) {
	t.Parallel()
	for _, v := range []string{
		"plain", "two words", "it's", "'quoted'", `back\slash`, "key=value", "p@ss:w/rd?a=1&b#c%20+", "رمز",
	} {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			got := connect(t, PostgresConfig{User: v, Password: v, Name: v})
			if want := (login{v, v, v}); got != want {
				t.Errorf("logged in with %+v, want %+v", got, want)
			}
		})
	}
}

func TestConnectOpensTheConfiguredDatabaseWhenThePasswordIsEmpty(t *testing.T) {
	t.Parallel()
	got := connect(t, PostgresConfig{User: "app", Name: "games"})
	if got.database != "games" {
		t.Errorf("opened database %q, want games", got.database)
	}
}
