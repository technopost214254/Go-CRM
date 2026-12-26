package crm

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"regexp"
	"strings"
)

type Attachment struct {
	Name    string
	Content []byte
}

var invalidName = regexp.MustCompile(`[^a-zA-Z0-9_ .()-]`)

func fileColumn(key string) string {
	switch key {
	case "emails":
		return "email_id"
	case "activities":
		return "activity_id"
	}
	return ""
}
func storeFile(tx *sql.Tx, col string, id int64, f Attachment) error {
	name := invalidName.ReplaceAllString(strings.TrimSpace(f.Name), "_")
	if col == "" || len(name) > 200 || name == "" || len(f.Content) == 0 || len(f.Content) > 1<<20 {
		return problem("Choose a named file up to 1 MiB.")
	}
	var n int
	if err := tx.QueryRow("SELECT COUNT(*) FROM mahi_files WHERE "+col+"=?", id).Scan(&n); err != nil {
		return err
	}
	if n >= 5 {
		return problem("Up to five files are allowed.")
	}
	_, err := tx.Exec("INSERT INTO mahi_files("+col+",name,content) VALUES (?,?,?)", id, name, f.Content)
	return err
}
func (s service) file(r Resource, c command) (any, error) {
	col := fileColumn(r.Key)
	if col == "" {
		return nil, denied
	}
	row, err := s.record(r, c.ID)
	if err != nil {
		return nil, err
	}
	where := " WHERE " + col + "=? AND id=?"
	if c.Action == "detach" {
		if !r.Can(s.u, "edit") || r.Key == "emails" && row["source"] != "draft" {
			return nil, denied
		}
		_, err = s.tx.Exec("DELETE FROM mahi_files"+where, c.ID, c.Value)
		return object{}, err
	}
	var f Attachment
	err = s.tx.QueryRow("SELECT name,content FROM mahi_files"+where, c.ID, c.Value).Scan(&f.Name, &f.Content)
	return f, err
}
func writeMessage(w io.Writer, from, host string, m Message) error {
	if _, err := fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMessage-ID: <mahi-%d@%s>\r\nMIME-Version: 1.0\r\n", from, m.To, mime.QEncoding.Encode("utf-8", m.Subject), m.EmailID, host); err != nil {
		return err
	}
	multi := multipart.NewWriter(w)
	if _, err := fmt.Fprintf(w, "Content-Type: multipart/mixed; boundary=%q\r\n\r\n", multi.Boundary()); err != nil {
		return err
	}
	parts := append([]Attachment{{Content: []byte(m.Body)}}, m.Files...)
	for i, f := range parts {
		h := textproto.MIMEHeader{}
		h.Set("Content-Transfer-Encoding", "base64")
		h.Set("Content-Type", "text/plain; charset=UTF-8")
		if i > 0 {
			h.Set("Content-Type", "application/octet-stream")
			h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
		}
		p, err := multi.CreatePart(h)
		if err != nil {
			return err
		}
		for len(f.Content) > 0 {
			n := min(len(f.Content), 57)
			if _, err = fmt.Fprint(p, base64.StdEncoding.EncodeToString(f.Content[:n]), "\r\n"); err != nil {
				return err
			}
			f.Content = f.Content[n:]
		}
	}
	return multi.Close()
}
