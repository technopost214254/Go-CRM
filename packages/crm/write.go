package crm

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"mahi-go-crm/packages/user"
)

var number = regexp.MustCompile("^-?[0-9]{1,8}([.][0-9]{1,4})?$")

func amount(raw string) (decimal.Decimal, error) {
	if raw == "" {
		return decimal.Zero, nil
	}
	if !number.MatchString(raw) {
		return decimal.Zero, problem("Use up to eight digits and four decimal places.")
	}
	return decimal.NewFromString(raw)
}
func (s service) ref(key, raw string) (Row, error) {
	target, ok := Find(key)
	if !ok || !target.lookup(s.u) {
		return nil, denied
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return nil, problem("Choose a valid linked record.")
	}
	return s.record(target, id)
}
func password(raw string) (string, error) {
	if len(strings.TrimSpace(raw)) < 12 || len(raw) > 72 {
		return "", problem("Use a password of 12 to 72 bytes.")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(raw), 12)
	return string(h), err
}

func (s service) profile(v Row) (any, error) {
	if len(v) == 0 {
		return s.one("SELECT name,email FROM users WHERE id=?", s.u.ID)
	}
	if strings.TrimSpace(v["name"]) == "" || !user.ValidEmail(v["email"]) {
		return nil, problem("Enter your name and email.")
	}
	var old string
	if err := s.tx.QueryRow("SELECT password FROM users WHERE id=? FOR UPDATE", s.u.ID).Scan(&old); err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(old), []byte(v["current"])) != nil {
		return nil, problem("Current password is incorrect.")
	}
	if v["password"] != "" {
		var err error
		old, err = password(v["password"])
		if err != nil {
			return nil, err
		}
	}
	_, err := s.tx.Exec("UPDATE users SET name=?,email=?,password=?,updated_at=NOW() WHERE id=?", v["name"], v["email"], old, s.u.ID)
	return object{}, err
}

func (s service) value(f Field, x string) (any, error) {
	if f.Type == "check" {
		return x == "1", nil
	}
	if x == "" {
		if f.Required {
			return nil, bad("%s is required.", strings.ReplaceAll(f.Name, "_", " "))
		}
		switch f.Type {
		case "integer", "percent", "adjust":
			return 0, nil
		}
		return nil, nil
	}
	if len(x) > 255 && f.Type != "textarea" && f.Type != "permissions" && !synthetic(f) {
		return nil, bad("%s is too long.", f.Name)
	}
	switch f.Type {
	case "integer":
		n, err := strconv.Atoi(x)
		if err != nil || n < 0 || n > 2147483647 {
			return nil, problem("Enter a non-negative whole number.")
		}
		return n, nil
	case "money", "percent", "adjust":
		n, err := amount(x)
		if err != nil {
			return nil, err
		}
		if f.Type != "adjust" && n.IsNegative() || f.Type == "percent" && n.GreaterThan(decimal.NewFromInt(100)) {
			return nil, bad("Invalid %s.", f.Name)
		}
		return n.String(), nil
	case "date", "datetime-local":
		layout := "2006-01-02"
		if f.Type == "datetime-local" {
			layout += "T15:04"
		}
		if len(x) > len(layout) {
			x = x[:len(layout)]
		}
		t, err := time.Parse(layout, x)
		if err != nil {
			return nil, bad("Check %s.", f.Name)
		}
		return t, nil
	case "email", "emails":
		if !user.ValidEmail(x) {
			return nil, problem("Enter a valid email address.")
		}
		if f.Type == "email" {
			return x, nil
		}
		return asJSON([]Row{{"value": x, "label": "work"}}), nil
	case "phones":
		return asJSON([]Row{{"value": x, "label": "work"}}), nil
	case "address":
		return asJSON(Row{"address": x}), nil
	case "permissions":
		var permissions []string
		if json.Unmarshal([]byte(x), &permissions) != nil {
			return nil, problem("Invalid permissions.")
		}
		return asJSON(permissions), nil
	}
	if strings.HasPrefix(f.Type, "@") {
		if _, err := s.ref(f.Type[1:], x); err != nil {
			return nil, err
		}
	} else if strings.Contains(f.Type, "|") && !slices.Contains(strings.Split(f.Type, "|"), x) {
		return nil, bad("Invalid %s.", f.Name)
	}
	return x, nil
}

func (s service) save(r Resource, id int64, v Row) (int64, error) {
	creating := id == 0
	old := Row{}
	var err error
	if !creating {
		old, err = s.record(r, id)
		if err != nil {
			return 0, err
		}
		if r.Key == "roles" && id == 1 || r.Key == "users" && id == s.u.ID {
			return 0, problem("Use your profile to change your own account. The administrator role is protected.")
		}
	}
	fields, err := s.fields(r)
	if err != nil {
		return 0, err
	}
	data := object{}
	attrs := object{}
	for _, f := range fields {
		x := strings.TrimSpace(v[f.Name])
		if f.Type == "password" {
			continue
		}
		val, err := s.value(f, x)
		if err != nil {
			return 0, err
		}
		if strings.HasPrefix(f.Name, "attr_") {
			attrs[f.Name] = val
			continue
		}
		if !synthetic(f) {
			data[f.Name] = val
		}
	}
	now := time.Now().UTC()
	if r.Key != "lead_pipeline_stages" {
		if creating {
			data["created_at"] = now
		}
		data["updated_at"] = now
	}
	if r.Owned && creating {
		data["user_id"] = s.u.ID
	}
	if r.Owned && s.u.Kind == "all" && v["user_id"] != "" {
		if _, err = s.ref("users", v["user_id"]); err != nil {
			return 0, err
		}
		data["user_id"] = v["user_id"]
	}
	switch r.Key {
	case "users":
		if creating || v["password"] != "" {
			p, err := password(v["password"])
			if err != nil {
				return 0, err
			}
			data["password"] = p
		}
	case "lead_pipeline_stages":
		if !creating && (old["lead_pipeline_id"] != v["lead_pipeline_id"] || old["code"] != v["code"]) {
			return 0, problem("Stage code and pipeline cannot change.")
		}
		if n, _ := strconv.Atoi(v["probability"]); n > 100 {
			return 0, problem("Probability cannot exceed 100.")
		}
	case "attributes":
		if !creating && (old["type"] != v["type"] || old["entity_type"] != v["entity_type"]) {
			return 0, problem("Field type and entity cannot change.")
		}
	case "leads":
		if err = s.stage(data, v["lead_pipeline_stage_id"], old); err != nil {
			return 0, err
		}
	case "activities":
		if v["schedule_from"] != "" && v["schedule_to"] != "" && v["schedule_from"] > v["schedule_to"] {
			return 0, problem("End must follow start.")
		}
	case "product_inventories":
		if v["warehouse_location_id"] != "" {
			loc, err := s.ref("warehouse_locations", v["warehouse_location_id"])
			if err != nil {
				return 0, err
			}
			if loc["warehouse_id"] != v["warehouse_id"] {
				return 0, problem("Choose a location in this warehouse.")
			}
		}
		n, _ := strconv.Atoi(v["in_stock"])
		a, _ := strconv.Atoi(v["allocated"])
		if a > n {
			return 0, problem("Allocation exceeds stock.")
		}
		var count int
		if err = s.tx.QueryRow("SELECT COUNT(*) FROM product_inventories WHERE product_id=? AND warehouse_id=? AND warehouse_location_id <=> ? AND id<>?", v["product_id"], v["warehouse_id"], data["warehouse_location_id"], id).Scan(&count); err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, problem("Update the existing inventory for this location.")
		}
	case "web_forms":
		if creating {
			data["form_id"] = rand.Text()
		}
		data["submit_success_action"] = "message"
	case "emails":
		if !creating && old["source"] != "draft" {
			return 0, problem("Only drafts can be edited.")
		}
		data["source"] = "draft"
		data["user_type"] = "user"
		data["folders"] = asJSON([]string{"draft"})
		data["reply_to"] = asJSON([]string{v["recipient"]})
		if creating {
			data["message_id"] = rand.Text()
		}
	case "marketing_campaigns":
		if old["status"] == "1" {
			return 0, problem("A scheduled campaign cannot be edited.")
		}
		data["type"] = "email"
		data["status"] = 0
	case "webhooks":
		if !regexp.MustCompile("^[a-z0-9_-]{1,40}$").MatchString(v["end_point"]) {
			return 0, problem("Use the configured webhook alias, e.g. sales.")
		}
		data["method"] = "POST"
		data["payload_type"] = "raw"
		data["raw_payload_type"] = "json"
	case "workflows":
		data["entity_type"] = strings.Split(v["event"], ".")[0]
		data["conditions"] = asJSON(Row{"contains": v["contains"]})
		data["actions"] = asJSON(Row{"task": v["task"]})
	}
	id, err = s.write(r.Key, id, data)
	if err != nil {
		return 0, err
	}
	if r.Key == "emails" && v["quote_id"] != "" {
		lead, e := s.ref("leads", v["lead_id"])
		if e != nil {
			return 0, e
		}
		leadID, _ := strconv.ParseInt(lead["id"], 10, 64)
		pdf, e := s.leadQuote(command{Action: "quotePDF", Resource: "leads", ID: leadID, Value: v["quote_id"]})
		if e != nil {
			return 0, e
		}
		if e = storeFile(s.tx, "email_id", id, pdf); e != nil {
			return 0, e
		}
	}
	if v["file"] != "" {
		b, e := base64.StdEncoding.DecodeString(v["file"])
		if e != nil {
			return 0, problem("Invalid file.")
		}
		if err = storeFile(s.tx, fileColumn(r.Key), id, Attachment{v["filename"], b}); err != nil {
			return 0, err
		}
	}
	if err = s.relations(r, id, v, fields, attrs); err != nil {
		return 0, err
	}
	if r.Key == "leads" {
		if err = s.recordChange(id, old, v["lead_pipeline_stage_id"]); err != nil {
			return 0, err
		}
	}
	if err = s.after(r, id, v, creating); err != nil {
		return 0, err
	}
	return id, nil
}

func (s service) write(table string, id int64, data object) (int64, error) {
	sets := []string{}
	args := []any{}
	for name, val := range data {
		sets = append(sets, qi(name)+"=?")
		args = append(args, val)
	}
	if id != 0 {
		_, err := s.tx.Exec("UPDATE "+qi(table)+" SET "+strings.Join(sets, ",")+" WHERE id=?", append(args, id)...)
		return id, err
	}
	res, err := s.tx.Exec("INSERT INTO "+qi(table)+" SET "+strings.Join(sets, ","), args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s service) stage(data object, raw string, old Row) error {
	stage, err := s.ref("lead_pipeline_stages", raw)
	if err != nil {
		return err
	}
	data["lead_pipeline_id"] = stage["lead_pipeline_id"]
	data["lead_pipeline_stage_id"] = raw
	closed := stage["code"] == "won" || stage["code"] == "lost"
	data["status"] = stage["code"] == "won"
	if !closed {
		data["closed_at"] = nil
	} else if old["lead_pipeline_stage_id"] != raw {
		data["closed_at"] = time.Now().UTC()
	}
	if stage["code"] != "lost" {
		data["lost_reason"] = nil
	}
	return nil
}

func (s service) move(r Resource, c command) error {
	if !r.Can(s.u, "edit") || c.ID == 0 {
		return denied
	}
	old, err := s.record(r, c.ID)
	if err != nil {
		return err
	}
	data := object{"updated_at": time.Now().UTC()}
	switch r.Key {
	case "leads":
		if err = s.transition(c, old, data); err != nil {
			return err
		}
	case "activities":
		data["is_done"] = c.Value == "1"
	default:
		return denied
	}
	if _, err = s.write(r.Key, c.ID, data); err != nil {
		return err
	}
	return s.after(r, c.ID, old, false)
}

func (s service) remove(r Resource, id int64) error {
	item, err := s.record(r, id)
	if err != nil {
		return err
	}
	if r.Key == "roles" && id == 1 || r.Key == "users" && id == s.u.ID || r.Key == "lead_pipelines" && item["is_default"] == "1" {
		return problem("This record is protected.")
	}
	if r.Key == "marketing_campaigns" && item["status"] == "1" {
		return problem("A scheduled campaign cannot be removed.")
	}
	// Reject deletion when MySQL would silently remove other business records.
	deps := map[string][]string{
		"roles": {"users.role_id"}, "users": {"leads.user_id", "persons.user_id", "organizations.user_id", "activities.user_id", "quotes.user_id", "tags.user_id"},
		"lead_pipelines": {"lead_pipeline_stages.lead_pipeline_id", "leads.lead_pipeline_id"}, "lead_pipeline_stages": {"leads.lead_pipeline_stage_id"},
		"persons": {"quotes.person_id", "leads.person_id"}, "products": {"quote_items.product_id", "lead_products.product_id", "product_inventories.product_id"},
		"warehouses": {"warehouse_locations.warehouse_id", "product_inventories.warehouse_id"}, "warehouse_locations": {"product_inventories.warehouse_location_id"},
		"email_templates": {"marketing_campaigns.marketing_template_id"}, "marketing_events": {"marketing_campaigns.marketing_event_id"},
	}
	for _, dep := range deps[r.Key] {
		table, col, _ := strings.Cut(dep, ".")
		var exists bool
		if err = s.tx.QueryRow("SELECT EXISTS(SELECT 1 FROM "+qi(table)+" WHERE "+qi(col)+"=?)", id).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return problem("This record is still in use. Reassign its linked records first.")
		}
	}
	if err = s.trigger(r, id, item, ".delete.before"); err != nil {
		return err
	}
	if _, err = s.tx.Exec("DELETE FROM attribute_values WHERE entity_type=? AND entity_id=?", r.Key, id); err != nil {
		return err
	}
	_, err = s.tx.Exec("DELETE FROM "+qi(r.Key)+" WHERE id=?", id)
	return err
}
