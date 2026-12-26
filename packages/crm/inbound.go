package crm

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
	"mahi-go-crm/packages"
)

// SyncInbox reads the latest 50 messages without changing the source mailbox.
func SyncInbox(db *sql.DB, c packages.Environment) error {
	host, user, pass := c.EnvString("IMAP_HOST"), c.EnvString("IMAP_USERNAME"), c.EnvString("IMAP_PASSWORD")
	if !c.EnvBool("IMAP_ENABLED", false) || host == "" || user == "" || pass == "" {
		return errors.New("configure IMAP_ENABLED and IMAP credentials first")
	}
	im, err := client.DialWithDialerTLS(&net.Dialer{Timeout: 15 * time.Second}, net.JoinHostPort(host, c.EnvString("IMAP_PORT", "993")), &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	defer im.Logout()
	im.Timeout = 60 * time.Second
	if err = im.Login(user, pass); err != nil {
		return err
	}
	box, err := im.Select("INBOX", true)
	if err != nil || box.Messages == 0 {
		return err
	}
	start := uint32(1)
	if box.Messages > 50 {
		start = box.Messages - 49
	}
	for i := start; i <= box.Messages; i++ {
		seq := new(imap.SeqSet)
		seq.AddNum(i)
		section := &imap.BodySectionName{Peek: true, Partial: []int{0, 2 << 20}}
		ch := make(chan *imap.Message, 1)
		if err = im.Fetch(seq, []imap.FetchItem{section.FetchItem(), imap.FetchRFC822Size}, ch); err != nil {
			return err
		}
		m := <-ch
		if m == nil || m.Size > 2<<20 {
			continue
		}
		body := m.GetBody(section)
		if body == nil {
			continue
		}
		raw, err := io.ReadAll(body)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if err = ImportMessage(tx, raw); err != nil {
			tx.Rollback()
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func ImportMessage(tx *sql.Tx, raw []byte) error {
	reader, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer reader.Close()
	from, err := reader.Header.AddressList("From")
	if err != nil || len(from) == 0 {
		return errors.New("missing sender")
	}
	address := from[0].Address
	subject, _ := reader.Header.Subject()
	id, _ := reader.Header.MessageID()
	if id == "" || len(id) > 255 {
		id = fmt.Sprintf("%x", sha256.Sum256(raw))
	}
	body := ""
	var files []Attachment
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h, ok := part.Header.(*mail.AttachmentHeader); ok && len(files) < 5 {
			name, _ := h.Filename()
			b, e := io.ReadAll(io.LimitReader(part.Body, (1<<20)+1))
			if e != nil {
				return e
			}
			if name != "" && len(name) <= 200 && len(b) > 0 && len(b) <= 1<<20 {
				files = append(files, Attachment{name, b})
			}
		}
		if h, ok := part.Header.(*mail.InlineHeader); ok {
			kind, _, _ := h.ContentType()
			if kind == "text/plain" || kind == "text/html" && body == "" {
				b, err := io.ReadAll(io.LimitReader(part.Body, 60000))
				if err != nil {
					return err
				}
				body = strings.ToValidUTF8(string(b), "")

			}
		}
	}
	res, err := tx.Exec("INSERT INTO emails(subject,source,user_type,name,reply,folders,sender,reply_to,message_id,person_id,created_at) VALUES(?,'inbox','person',?,?,JSON_ARRAY('inbox'),JSON_ARRAY(?),JSON_ARRAY(?),?,(SELECT id FROM persons WHERE JSON_CONTAINS(emails,JSON_OBJECT('value',?)) ORDER BY id LIMIT 1),NOW()) ON DUPLICATE KEY UPDATE id=id", subject, from[0].Name, body, address, address, id, address)
	if err != nil {
		return err
	}
	inserted, err := res.LastInsertId()
	if err != nil || inserted == 0 {
		return err
	}
	for _, f := range files {
		if err = storeFile(tx, "email_id", inserted, f); err != nil {
			return err
		}
	}
	return nil
}
