package crm

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"

	"net"
	"net/smtp"
	"strings"
	"time"

	"mahi-go-crm/packages"
	"mahi-go-crm/packages/user"
)

// Worker is an explicit process. The HTTP application never contacts SMTP.
func Worker(ctx context.Context, db *sql.DB, c packages.Environment) error {
	host, port := c.EnvString("SMTP_HOST"), c.EnvString("SMTP_PORT", "587")
	name, pass, from := c.EnvString("SMTP_USERNAME"), c.EnvString("SMTP_PASSWORD"), c.EnvString("SMTP_FROM")
	if !c.EnvBool("MAIL_ENABLED", false) || host == "" || !user.ValidEmail(from) || name == "" || pass == "" {
		return errors.New("configure MAIL_ENABLED, SMTP_HOST, SMTP_USERNAME, SMTP_PASSWORD and SMTP_FROM to start the worker")
	}
	deliver := func(m Message) error {
		if !user.ValidEmail(m.To) || strings.ContainsAny(m.Subject, "\r\n") {
			return errors.New("invalid message")
		}
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 10*time.Second)
		if err != nil {
			return err
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(30 * time.Second))
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()
		if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
		if err = client.Auth(smtp.PlainAuth("", name, pass, host)); err != nil {
			return err
		}
		if err = client.Mail(from); err != nil {
			return err
		}
		if err = client.Rcpt(m.To); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if err = writeMessage(w, from, host, m); err != nil {
			return err
		}
		return w.Close()
	}
	for {
		if err := deliverNext(db, deliver); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}

func deliverNext(db *sql.DB, deliver func(Message) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ProcessMail(tx, deliver); err != nil {
		return err
	}
	return tx.Commit()
}

func ProcessMail(tx *sql.Tx, deliver func(Message) error) error {
	var id int64
	var payload string
	var attempts int
	err := tx.QueryRow("SELECT id,payload,attempts FROM jobs WHERE queue='mahi.mail' AND available_at<=UNIX_TIMESTAMP() ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED").Scan(&id, &payload, &attempts)
	if err != nil {
		return err
	}
	var msg Message
	if err = json.Unmarshal([]byte(payload), &msg); err != nil {
		return err
	}
	var source string
	err = tx.QueryRow("SELECT source FROM emails WHERE id=? FOR UPDATE", msg.EmailID).Scan(&source)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if source == "queued" {
		rows, e := tx.Query("SELECT name,content FROM mahi_files WHERE email_id=? ORDER BY id", msg.EmailID)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var f Attachment
			if e = rows.Scan(&f.Name, &f.Content); e != nil {
				return e
			}
			msg.Files = append(msg.Files, f)
		}
		if e = rows.Err(); e != nil {
			return e
		}
		state := "sent"
		if err = deliver(msg); err != nil {
			if attempts < 2 {
				_, err = tx.Exec("UPDATE jobs SET attempts=attempts+1,available_at=UNIX_TIMESTAMP()+? WHERE id=?", 60*(attempts+1), id)
				return err
			}
			state = "failed"
			if _, err = tx.Exec("INSERT INTO failed_jobs(uuid,connection,queue,payload,exception,failed_at) VALUES(?,'mysql','mahi.mail',?,'SMTP delivery failed',NOW())", rand.Text(), payload); err != nil {
				return err
			}
		}
		if _, err = tx.Exec("UPDATE emails SET source=?,folders=JSON_ARRAY(?),updated_at=NOW() WHERE id=?", state, state, msg.EmailID); err != nil {
			return err
		}
	}
	_, err = tx.Exec("DELETE FROM jobs WHERE id=?", id)
	return err
}
