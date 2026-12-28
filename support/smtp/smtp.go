package smtp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

const (
	implicitTLSPort = 465
	deliveryTimeout = 30 * time.Second
)

type Transport struct {
	Host     string
	Port     int
	Username string
	Password string
	Scheme   string
}

func FromEnv(env *config.Env) Transport {
	return Transport{
		Host:     env.String("MAIL_HOST", "127.0.0.1"),
		Port:     env.Int("MAIL_PORT", 2525),
		Username: env.String("MAIL_USERNAME", ""),
		Password: env.String("MAIL_PASSWORD", ""),
		Scheme:   env.String("MAIL_SCHEME", ""),
	}
}

func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()

	client, err := t.connect(ctx)
	if err != nil {
		return fmt.Errorf("connect to mail server: %w", err)
	}
	defer client.Close()

	if err := deliver(client, email, message); err != nil {
		return fmt.Errorf("deliver mail: %w", err)
	}

	return client.Quit()
}

func (t Transport) connect(ctx context.Context) (*smtp.Client, error) {
	address := net.JoinHostPort(t.Host, strconv.Itoa(t.Port))

	connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}

	if deadline, ok := ctx.Deadline(); ok {
		if err := connection.SetDeadline(deadline); err != nil {
			return nil, errors.Join(err, connection.Close())
		}
	}

	if t.Scheme == "smtps" || t.Port == implicitTLSPort {
		connection = tls.Client(connection, &tls.Config{ServerName: t.Host})
	}

	client, err := smtp.NewClient(connection, t.Host)
	if err != nil {
		return nil, errors.Join(err, connection.Close())
	}

	if err := t.secure(client); err != nil {
		return nil, errors.Join(err, client.Close())
	}

	return client, nil
}

func (t Transport) secure(client *smtp.Client) error {
	_, encrypted := client.TLSConnectionState()

	if offered, _ := client.Extension("STARTTLS"); offered && !encrypted {
		if err := client.StartTLS(&tls.Config{ServerName: t.Host}); err != nil {
			return err
		}
	}

	if t.Username == "" {
		return nil
	}

	return client.Auth(smtp.PlainAuth("", t.Username, t.Password, t.Host))
}

func deliver(client *smtp.Client, email *mail.Email, message []byte) error {
	if err := client.Mail(email.From.Email); err != nil {
		return err
	}

	for _, recipients := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, recipient := range recipients {
			if err := client.Rcpt(recipient.Email); err != nil {
				return err
			}
		}
	}

	body, err := client.Data()
	if err != nil {
		return err
	}

	if _, err := body.Write(message); err != nil {
		return err
	}

	return body.Close()
}
