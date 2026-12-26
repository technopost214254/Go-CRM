package crm

import (
	"database/sql"
	"errors"
	"mahi-go-crm/extensions"
	leadview "mahi-go-crm/pkg/leadview/v1"
	"strconv"
	"strings"
	"time"
)

func (s service) leadView(id int64) (any, error) {
	r, _ := Find("leads")
	lead, err := s.detail(r, id)
	if err != nil {
		return nil, err
	}
	pipeline, err := s.one("SELECT p.name,p.rotten_days,st.code FROM lead_pipelines p LEFT JOIN lead_pipeline_stages st ON st.id=? AND st.lead_pipeline_id=p.id WHERE p.id=?", lead["lead_pipeline_stage_id"], lead["lead_pipeline_id"])
	if err != nil {
		return nil, err
	}
	created, _ := time.Parse("2006-01-02T15:04:05", lead["created_at"])
	days, _ := strconv.Atoi(pipeline["rotten_days"])
	snapshot := leadview.Snapshot{ID: id, Title: lead["title"], Stage: pipeline["code"], Value: lead["lead_value"], CreatedAt: created, Now: time.Now().UTC(), RottenDays: days}
	rights := map[string]object{}
	result := object{"lead": lead, "pipeline": pipeline, "rights": rights, "panels": leadview.Render(snapshot, extensions.LeadModules()...)}
	for _, key := range []string{"persons", "activities", "quotes", "products", "emails", "tags"} {
		ref, _ := Find(key)
		if !ref.Can(s.u, "view") {
			continue
		}
		rights[key] = object{"create": ref.Can(s.u, "create"), "edit": ref.Can(s.u, "edit"), "delete": ref.Can(s.u, "delete")}
		switch key {
		case "persons":
			result["person"], err = s.leadContact(lead["person_id"])
		case "activities", "quotes", "emails":
			result[key], err = s.relatedRecords(ref, id)
		}
		if err != nil {
			return nil, err
		}
	}
	history, err := s.rows("SELECT h.title,h.created_at,u.name AS actor,'system' AS type FROM mahi_lead_history h LEFT JOIN users u ON u.id=h.actor_id WHERE h.lead_id=? ORDER BY h.id DESC", id)
	if err != nil {
		return nil, err
	}
	result["history"] = history
	return result, nil
}

func (s service) leadContact(id string) (Row, error) {
	if id == "" {
		return nil, nil
	}
	people, _ := Find("persons")
	scope, args := people.scope(s.u)
	person, err := s.one("SELECT id,name,emails,contact_numbers,job_title,organization_id FROM persons WHERE "+scope+" AND id=?", append(args, id)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	normalize(people, person)
	if person["organization_id"] == "" {
		return person, nil
	}
	org, _ := Find("organizations")
	where, params := org.scope(s.u)
	company, err := s.one("SELECT name FROM organizations WHERE "+where+" AND id=?", append(params, person["organization_id"])...)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	person["organization"] = company["name"]
	return person, nil
}

func (s service) relatedRecords(ref Resource, id int64) ([]Row, error) {
	where := map[string]string{
		"activities": "id IN (SELECT activity_id FROM lead_activities WHERE lead_id=?)",
		"quotes":     "id IN (SELECT quote_id FROM lead_quotes WHERE lead_id=?)",
		"emails":     "lead_id=?",
	}
	scope, args := ref.scope(s.u)
	rows, err := s.rows("SELECT * FROM "+qi(ref.Key)+" WHERE "+scope+" AND "+where[ref.Key]+" ORDER BY created_at DESC,id DESC", append(args, id)...)
	if err != nil {
		return nil, err
	}
	for _, v := range rows {
		normalize(ref, v)
	}
	if ref.Key != "activities" {
		return rows, nil
	}
	participants, err := s.participants(scope, args, id)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row["participants_text"] = strings.Join(participants[row["id"]], ", ")
	}
	return rows, nil
}

func (s service) participants(scope string, args []any, id int64) (map[string][]string, error) {
	out := map[string][]string{}
	for _, key := range []string{"persons", "users"} {
		r, _ := Find(key)
		if !r.Can(s.u, "view") {
			continue
		}
		w, a := r.scope(s.u)
		rows, err := s.rows("SELECT p.activity_id,t.name FROM activity_participants p JOIN (SELECT id,name FROM "+key+" WHERE "+w+") t ON t.id=p."+strings.TrimSuffix(key, "s")+"_id WHERE p.activity_id IN (SELECT id FROM activities WHERE "+scope+" AND id IN (SELECT activity_id FROM lead_activities WHERE lead_id=?))", append(append(a, args...), id)...)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			out[v["activity_id"]] = append(out[v["activity_id"]], v["name"])
		}
	}
	return out, nil
}

func (s service) recordChange(id int64, old Row, next string) error {
	title := "Lead updated"
	if old["id"] == "" {
		title = "Lead created"
	} else if old["lead_pipeline_stage_id"] != next {
		var from, to string
		if err := s.tx.QueryRow("SELECT COALESCE((SELECT name FROM lead_pipeline_stages WHERE id=?),'Unassigned'),name FROM lead_pipeline_stages WHERE id=?", old["lead_pipeline_stage_id"], next).Scan(&from, &to); err != nil {
			return err
		}
		title = from + " → " + to
	}
	_, err := s.tx.Exec("INSERT INTO mahi_lead_history(lead_id,actor_id,title,created_at) VALUES(?,?,?,UTC_TIMESTAMP())", id, s.u.ID, title)
	return err
}

func (s service) transition(c command, old Row, data object) error {
	stage, err := s.ref("lead_pipeline_stages", c.Value)
	if err != nil {
		return err
	}
	if c.Action != "bulkMove" && stage["lead_pipeline_id"] != old["lead_pipeline_id"] {
		return problem("Select a stage in this pipeline.")
	}
	if expected := c.Values["previous"]; expected != "" && expected != old["lead_pipeline_stage_id"] {
		return problem("Stage changed. Refresh this lead before moving it.")
	}
	if err = s.stage(data, c.Value, old); err != nil {
		return err
	}
	if raw := c.Values["closed_at"]; raw != "" {
		t, e := time.Parse("2006-01-02T15:04", raw)
		if e != nil || !(stage["code"] == "won" || stage["code"] == "lost") {
			return problem("Invalid closing date.")
		}
		data["closed_at"] = t
	}
	if stage["code"] == "won" && c.Values["lead_value"] != "" {
		n, e := amount(c.Values["lead_value"])
		if e != nil || n.IsNegative() {
			return problem("Invalid won value.")
		}
		data["lead_value"] = n.String()
	}
	if stage["code"] == "lost" {
		reason := strings.TrimSpace(c.Values["lost_reason"])
		if len(reason) > 4000 {
			return problem("Reason is too long.")
		}
		data["lost_reason"] = reason
	}
	return s.recordChange(c.ID, old, c.Value)
}

// A quick edit must not submit an old copy of the other fields.
func (s service) leadField(r Resource, c command) error {
	if r.Key != "leads" || !r.Can(s.u, "edit") {
		return denied
	}
	row, err := s.record(r, c.ID)
	if err != nil {
		return err
	}
	changed := object{"updated_at": time.Now().UTC()}
	switch c.Filter {
	case "description":
		changed["description"] = c.Value
	case "person_id":
		if !s.u.Allows("contacts") {
			return denied
		}
		changed["person_id"], err = s.value(Field{Type: "@persons"}, c.Value)
	case "tags":
		if !s.u.Allows("tags") {
			return denied
		}
		err = s.saveLinks(r, c.ID, Row{"tags": c.Value})
	case "items":
		if !s.u.Allows("products") {
			return denied
		}
		err = s.lines(r, c.ID, Row{"items": c.Value})
	default:
		return denied
	}
	if err != nil {
		return err
	}
	if _, err = s.write(r.Key, c.ID, changed); err != nil {
		return err
	}
	if err = s.recordChange(c.ID, row, row["lead_pipeline_stage_id"]); err != nil {
		return err
	}
	return s.after(r, c.ID, row, false)
}
