package crm

import (
	"database/sql"
	"mahi-go-crm/packages/user"
	"net/http"
	"strings"
)

func SubmitForm(tx *sql.Tx, req *http.Request, key string) (Row, error) {
	s := service{tx: tx}
	form, err := s.one("SELECT * FROM web_forms WHERE form_id=?", key)
	if err != nil {
		return nil, err
	}
	if req.Method == "GET" {
		if req.URL.Query().Get("submitted") == "1" {
			form["success"] = form["submit_success_content"]
		}
		return form, nil
	}
	req.Body = http.MaxBytesReader(nil, req.Body, 16384)
	if req.ParseForm() != nil {
		return nil, denied
	}
	name := strings.TrimSpace(req.PostForm.Get("name"))
	email := strings.TrimSpace(req.PostForm.Get("email"))
	if name == "" || len(name) > 150 || !user.ValidEmail(email) {
		return nil, denied
	}
	if err = s.tx.QueryRow("SELECT u.id FROM users u JOIN roles r ON u.role_id=r.id WHERE u.status=1 AND r.permission_type='all' ORDER BY u.id LIMIT 1").Scan(&s.u.ID); err != nil {
		return nil, err
	}
	s.u.Active = true
	s.u.Kind = "all"
	s.u.Visibility = "global"
	fields, err := PublicFields(tx, form)
	if err != nil {
		return nil, err
	}
	withFields := func(v Row) Row {
		for _, f := range fields {
			v[f.Name] = req.PostForm.Get(f.Name)
		}
		return v
	}
	people, _ := Find("persons")
	id, err := s.save(people, 0, withFields(Row{"name": name, "emails": email, "contact_numbers": req.PostForm.Get("phone")}))
	if err != nil {
		return nil, err
	}
	message := req.PostForm.Get("message")
	if form["create_lead"] == "1" {
		stage, err := s.one("SELECT st.id FROM lead_pipeline_stages st JOIN lead_pipelines p ON st.lead_pipeline_id=p.id WHERE p.is_default=1 ORDER BY st.sort_order LIMIT 1")
		if err != nil {
			return nil, err
		}
		leads, _ := Find("leads")
		_, err = s.save(leads, 0, withFields(Row{"title": name + " · " + form["title"], "description": message, "person_id": idstr(id), "lead_pipeline_stage_id": stage["id"]}))
		if err != nil {
			return nil, err
		}
	} else if message != "" {
		activities, _ := Find("activities")
		_, err = s.save(activities, 0, Row{"title": form["title"], "comment": message, "person": idstr(id), "type": "note"})
		if err != nil {
			return nil, err
		}
	}
	return form, nil
}

func PublicFields(tx *sql.Tx, form Row) ([]Field, error) {
	s := service{tx: tx}
	var required []Field
	for _, key := range []string{"persons", "leads"} {
		if key == "leads" && form["create_lead"] != "1" {
			continue
		}
		r, _ := Find(key)
		fs, err := s.fields(r)
		if err != nil {
			return nil, err
		}
		for _, f := range fs {
			if f.Required && strings.HasPrefix(f.Name, "attr_") {
				required = append(required, f)
			}
		}
	}
	return required, nil
}
