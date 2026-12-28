package mail

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Texto que o usuário lê em cada falha do servidor de e-mail (P1.1), com servidores falsos locais.
func TestSMTP_TextoDasFalhas(t *testing.T) {
	// Servidor que responde handler a cada conexão, em porta aleatória.
	serve := func(handler func(net.Conn)) ServerConfig {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		if handler == nil {
			l.Close() // porta sem ninguém: conexão recusada
		} else {
			go func() {
				conn, err := l.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				handler(conn)
			}()
		}
		return ServerConfig{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Security: SecurityNone, FromEmail: "de@exemplo.com"}
	}
	address := func(c ServerConfig) string { return c.Host + ":" + strconv.Itoa(c.Port) }

	// Nome que não existe, sem consultar DNS de fora.
	original := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("sem DNS no teste")
	}}
	t.Cleanup(func() { net.DefaultResolver = original })

	refused := serve(nil)
	silent := serve(func(c net.Conn) { time.Sleep(2 * time.Second) })
	closed := serve(func(net.Conn) {})
	unknown := ServerConfig{Host: "smtp.nao-existe.invalid", Port: 587, Security: SecurityNone, FromEmail: "de@exemplo.com"}
	denied := serve(func(c net.Conn) {
		r := bufio.NewReader(c)
		c.Write([]byte("220 ok\r\n"))
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case strings.HasPrefix(line, "EHLO"):
				c.Write([]byte("250-ok\r\n250 AUTH PLAIN\r\n"))
			case strings.HasPrefix(line, "AUTH"):
				c.Write([]byte("535 senha incorreta\r\n"))
			default:
				c.Write([]byte("221 ok\r\n"))
			}
		}
	})
	denied.Username, denied.Password = "usuario", "errada"

	for name, tc := range map[string]struct {
		cfg  ServerConfig
		want string
	}{
		"recusada":     {refused, "não foi possível conectar ao servidor de e-mail " + address(refused)},
		"nome":         {unknown, "não foi possível conectar ao servidor de e-mail smtp.nao-existe.invalid:587"},
		"sem resposta": {silent, "o servidor de e-mail " + address(silent) + " não respondeu a tempo"},
		"fechou":       {closed, "a conexão com o servidor de e-mail " + address(closed) + " foi interrompida"},
		"senha":        {denied, "autenticação recusada pelo servidor: 535 senha incorreta"},
	} {
		err := (&SMTPSender{Timeout: 500 * time.Millisecond}).Send(tc.cfg, testMessage)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: %v (esperava %q)", name, err, tc.want)
		}
	}
}
