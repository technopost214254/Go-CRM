package crm

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mahi-go-crm/packages"
)

func (s service) enqueueHooks(event, key string, id int64) error {
	hooks, err := s.rows("SELECT id,end_point FROM webhooks WHERE entity_type=?", event)
	if err != nil {
		return err
	}
	for _, hook := range hooks {
		data := object{"event": event, "entity": key, "id": id, "hook": hook["id"]}
		_, err = s.write("jobs", 0, object{"queue": "mahi.hook." + hook["end_point"], "payload": asJSON(data), "attempts": 0, "available_at": time.Now().Unix(), "created_at": time.Now().Unix()})
		if err != nil {
			return err
		}
	}
	return nil
}

// Only an operator-configured target is contacted. CRM users select its alias.
func HookWorker(ctx context.Context, db *sql.DB, c packages.Environment) error {
	alias, target, secret := c.EnvString("WEBHOOK_ALIAS"), c.EnvString("WEBHOOK_URL"), c.EnvString("WEBHOOK_SECRET")
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || alias == "" || secret == "" {
		return errors.New("set WEBHOOK_ALIAS, WEBHOOK_URL (HTTPS) and WEBHOOK_SECRET")
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	send := func(id int64, payload string) error {
		req, err := http.NewRequestWithContext(ctx, "POST", target, strings.NewReader(payload))
		if err != nil {
			return err
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Mahi-Signature", fmt.Sprintf("sha256=%x", mac.Sum(nil)))
		req.Header.Set("Idempotency-Key", idstr(id))
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return errors.New("delivery rejected")
		}
		return nil
	}
	for {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if err = ProcessHook(tx, alias, send); err != nil {
			tx.Rollback()
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		} else if err = tx.Commit(); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}

func ProcessHook(tx *sql.Tx, alias string, send func(int64, string) error) error {
	var id int64
	var payload string
	var attempts int
	queue := "mahi.hook." + alias
	if err := tx.QueryRow("SELECT id,payload,attempts FROM jobs WHERE queue=? AND available_at<=UNIX_TIMESTAMP() ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED", queue).Scan(&id, &payload, &attempts); err != nil {
		return err
	}
	if send(id, payload) != nil {
		if attempts < 2 {
			_, err := tx.Exec("UPDATE jobs SET attempts=attempts+1,available_at=UNIX_TIMESTAMP()+60 WHERE id=?", id)
			return err
		}
		if _, err := tx.Exec("INSERT INTO failed_jobs(uuid,connection,queue,payload,exception) VALUES(UUID(),'mysql',?,?,'Webhook delivery failed')", queue, payload); err != nil {
			return err
		}
	}
	_, err := tx.Exec("DELETE FROM jobs WHERE id=?", id)
	return err
}
