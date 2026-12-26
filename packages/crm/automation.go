package crm

import (
	"encoding/json"
	"strings"
	"time"
)

func (s service) after(r Resource, id int64, v Row, creating bool) error {
	suffix := ".update.after"
	if creating {
		suffix = ".create.after"
	}
	return s.trigger(r, id, v, suffix)
}
func (s service) trigger(r Resource, id int64, v Row, suffix string) error {
	event := map[string]string{"leads": "lead", "persons": "contacts.person", "quotes": "quote", "activities": "activity"}[r.Key]
	if event == "" {
		return nil
	}
	event += suffix
	rules, err := s.rows("SELECT conditions,actions FROM workflows WHERE event=?", event)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		var cond, action Row
		if json.Unmarshal([]byte(rule["conditions"]), &cond) != nil || json.Unmarshal([]byte(rule["actions"]), &action) != nil {
			continue
		}
		label := v[r.Label()]
		if action["task"] == "" || !strings.Contains(strings.ToLower(label), strings.ToLower(cond["contains"])) {
			continue
		}
		now := time.Now().UTC()
		task, err := s.write("activities", 0, object{"title": action["task"], "type": "task", "comment": label, "user_id": s.u.ID, "schedule_from": now.AddDate(0, 0, 1), "created_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		if suffix != ".delete.before" && (r.Key == "leads" || r.Key == "persons") {
			prefix := strings.TrimSuffix(r.Key, "s")
			if _, err = s.tx.Exec("INSERT INTO "+prefix+"_activities(activity_id,"+prefix+"_id) VALUES(?,?)", task, id); err != nil {
				return err
			}
		}
	}
	return s.enqueueHooks(event, r.Key, id)
}

type Message struct {
	To, Subject, Body string
	EmailID           int64
	Files             []Attachment `json:"-"`
}

func (s service) queue(r Resource, c command) error {
	if s.u.Kind != "all" || (r.Key != "emails" && r.Key != "marketing_campaigns") {
		return denied
	}
	row, err := s.record(r, c.ID)
	if err != nil {
		return err
	}
	normalize(r, row)
	msg := Message{Subject: row["subject"]}
	when := time.Now().Unix()
	if r.Key == "emails" {
		if row["source"] != "draft" {
			return problem("Only drafts can be queued.")
		}
		msg.To = row["recipient"]
		msg.Body = row["reply"]
		msg.EmailID = c.ID
		if _, err = s.write(r.Key, c.ID, object{"source": "queued", "folders": asJSON([]string{"outbox"})}); err != nil {
			return err
		}
	} else {
		if row["status"] == "1" {
			return problem("Already queued.")
		}
		msg.To = row["mail_to"]
		tpl, err := s.ref("email_templates", row["marketing_template_id"])
		if err != nil {
			return err
		}
		msg.Body = tpl["content"]
		if row["marketing_event_id"] != "" {
			event, err := s.ref("marketing_events", row["marketing_event_id"])
			if err != nil {
				return err
			}
			date, err := time.Parse("2006-01-02", event["date"][:10])
			if err != nil {
				return err
			}
			when = date.Unix()
		}
		res, err := s.tx.Exec("INSERT INTO emails(subject,reply,source,user_type,message_id,reply_to,folders,created_at) VALUES(?,?,'queued','user',UUID(),?,JSON_ARRAY('outbox'),NOW())", msg.Subject, msg.Body, asJSON([]string{msg.To}))
		if err != nil {
			return err
		}
		msg.EmailID, err = res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err = s.write(r.Key, c.ID, object{"status": 1}); err != nil {
			return err
		}
	}
	_, err = s.write("jobs", 0, object{"queue": "mahi.mail", "payload": asJSON(msg), "attempts": 0, "available_at": when, "created_at": time.Now().Unix()})
	return err
}
