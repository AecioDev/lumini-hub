package mail

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// slowSMTP atende uma conexão: cada resposta demora delay; com quit falso, fecha a conexão sem responder ao QUIT.
func slowSMTP(t *testing.T, delay time.Duration, quit bool) ServerConfig {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		reply := func(s string) { time.Sleep(delay); conn.Write([]byte(s + "\r\n")) }
		r := bufio.NewReader(conn)
		reply("220 ok")
		data := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case data:
				if line == ".\r\n" {
					data = false
					reply("250 ok")
				}
			case strings.HasPrefix(line, "DATA"):
				data = true
				reply("354 ok")
			case strings.HasPrefix(line, "QUIT"):
				if quit {
					reply("221 ok")
				}
				return
			default:
				reply("250 ok")
			}
		}
	}()
	addr := l.Addr().(*net.TCPAddr)
	return ServerConfig{Host: "127.0.0.1", Port: addr.Port, Security: SecurityNone, FromEmail: "de@exemplo.com"}
}

var testMessage = Message{To: "para@exemplo.com", Subject: "teste", Text: "oi"}

// Cada resposta fica dentro do prazo, mas a soma passa: o limite vale para o envio inteiro.
func TestSMTP_PrazoValeParaOEnvioInteiro(t *testing.T) {
	sender := &SMTPSender{Timeout: 300 * time.Millisecond}
	start := time.Now()
	err := sender.Send(slowSMTP(t, 100*time.Millisecond, true), testMessage)
	if err == nil || !strings.Contains(err.Error(), "não respondeu a tempo") {
		t.Fatalf("esperava estouro do prazo, veio %v", err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("demorou %v", took)
	}
}

func TestSMTP_FalhaNaDespedidaNaoEhFalhaDoEnvio(t *testing.T) {
	sender := &SMTPSender{Timeout: 2 * time.Second}
	if err := sender.Send(slowSMTP(t, 0, false), testMessage); err != nil {
		t.Fatalf("a mensagem foi aceita: %v", err)
	}
}
