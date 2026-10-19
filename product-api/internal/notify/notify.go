package notify

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Notifier 负责业务邮件通知（订单确认 / 联系留言 / 询价）。
// Enabled=false 或 Host 为空时仅写日志（本地可跑）；启用后走真实 SMTP。
type Notifier struct {
	enabled  bool
	dialTLS  bool
	from     string
	to       string
	host     string
	port     int
	username string
	password string
}

func NewNotifier(m MailConfig) *Notifier {
	return &Notifier{
		enabled:  m.Enabled,
		dialTLS:  m.DialTLS,
		from:     m.From,
		to:       m.To,
		host:     m.Host,
		port:     m.Port,
		username: m.Username,
		password: m.Password,
	}
}

type MailConfig struct {
	Enabled  bool
	Host     string
	Port     int
	DialTLS  bool // 465 显式 TLS；其余端口尝试 STARTTLS
	Username string
	Password string
	From     string
	To       string
}

// Send 统一入口：enabled 且配置完整时走 SMTP，否则写日志（本地可跑）。
func (n *Notifier) Send(subject, body string) error {
	if !n.enabled || n.host == "" || n.to == "" {
		logx.Infof("[notify:mock] to=%s subject=%s body=%s", n.to, subject, body)
		return nil
	}
	return n.sendSMTP(subject, body)
}

func (n *Notifier) sendSMTP(subject, body string) error {
	addr := net.JoinHostPort(n.host, strconv.Itoa(n.port))
	from := n.from
	if from == "" {
		from = n.username
	}
	msg := buildMessage(from, n.to, subject, body)

	var c *smtp.Client
	var err error
	if n.dialTLS {
		tlsCfg := &tls.Config{ServerName: n.host}
		conn, derr := tls.Dial("tcp", addr, tlsCfg)
		if derr != nil {
			return derr
		}
		c, err = smtp.NewClient(conn, n.host)
	} else {
		c, err = smtp.Dial(addr)
		if err == nil {
			if ok, _ := c.Extension("STARTTLS"); ok {
				if terr := c.StartTLS(&tls.Config{ServerName: n.host}); terr != nil {
					return terr
				}
			}
		}
	}
	if err != nil {
		return err
	}
	defer c.Quit()

	auth := smtp.PlainAuth("", n.username, n.password, n.host)
	if n.username != "" {
		if aerr := c.Auth(auth); aerr != nil {
			return aerr
		}
	}
	if err = c.Mail(from); err != nil {
		return err
	}
	if err = c.Rcpt(n.to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	_, err = w.Write([]byte(msg))
	if err != nil {
		return err
	}
	return w.Close()
}

func buildMessage(from, to, subject, body string) string {
	now := time.Now().Format(time.RFC1123Z)
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		from, to, subject, now, body,
	)
}

func (n *Notifier) OrderConfirm(orderNo, email string, amount float64, currency string) error {
	return n.Send(
		fmt.Sprintf("[LUMORA] Order confirmation %s", orderNo),
		fmt.Sprintf("Order %s placed by %s, total %.2f %s.\nView in admin console.", orderNo, email, amount, currency),
	)
}

func (n *Notifier) Contact(name, email, subject, message string) error {
	return n.Send(
		fmt.Sprintf("[LUMORA] New contact message from %s", name),
		fmt.Sprintf("From: %s <%s>\nSubject: %s\n\n%s", name, email, subject, message),
	)
}

func (n *Notifier) Inquiry(email string, itemCount int) error {
	return n.Send(
		fmt.Sprintf("[LUMORA] New inquiry from %s", email),
		fmt.Sprintf("Customer %s submitted an inquiry with %d item(s).", email, itemCount),
	)
}
