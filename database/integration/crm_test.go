//go:build integration

package integration

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"mahi-go-crm/packages/crm"
	"mahi-go-crm/packages/user"
	"mahi-go-crm/database/migrations"
)

func TestCRM(t *testing.T) {
	db, err := migrations.Connection(testApp(), migrations.Test)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	unique := rand.Text()
	email := unique + "@example.invalid"
	result, err := tx.Exec("INSERT INTO users(name,email,role_id,status) VALUES('Owner',?,1,1)", email)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := result.LastInsertId()
	current := user.Identity{ID: uid, Kind: "all", Active: true, Visibility: "global"}
	type values = map[string]string
	type obj = map[string]any
	call := func(code int, action, key string, options obj) obj {
		t.Helper()
		if options == nil {
			options = obj{}
		}
		options["action"] = action
		options["resource"] = key
		data, _ := json.Marshal(options)
		w := httptest.NewRecorder()
		crm.Serve(w, httptest.NewRequest("POST", "/admin/crm", bytes.NewReader(data)), db, user.Accounts{DB: tx}, current)
		if w.Code != code {
			t.Fatalf("%s %s expected %d got %d: %.150s", action, key, code, w.Code, w.Body.String())
		}
		var v obj
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	create := func(key string, v values) string {
		t.Helper()
		res := call(200, "save", key, obj{"values": v})
		call(200, "detail", key, obj{"id": res["id"]})
		return fmt.Sprint(res["id"])
	}
	menu := call(200, "menu", "", nil)
	for _, r := range menu["resources"].([]any) {
		k := r.(obj)["Key"].(string)
		call(200, "list", k, nil)
	}
	group := create("groups", values{"name": unique})
	role := create("roles", values{"name": unique, "permission_type": "custom", "permissions": "[\"leads\"]"})
	other := create("users", values{"name": "Other", "email": "b" + email, "password": rand.Text(), "role_id": role, "status": "1", "view_permission": "group", "groups": "[\"" + group + "\"]"})
	tag := create("tags", values{"name": "Blue", "color": "#0088bb"})
	org := create("organizations", values{"name": "Business", "address": "Area"})
	person := create("persons", values{"name": "Buyer", "emails": "buyer" + email, "organization_id": org, "contact_numbers": "555", "tags": "[\"" + tag + "\"]"})
	product := create("products", values{"name": "Book", "sku": unique, "price": "49.95", "quantity": "20"})
	warehouse := create("warehouses", values{"name": "Main", "contact_name": "Owner", "contact_emails": email, "contact_numbers": "555", "contact_address": "Street"})
	location := create("warehouse_locations", values{"name": "Shelf", "warehouse_id": warehouse})
	create("product_inventories", values{"product_id": product, "warehouse_id": warehouse, "warehouse_location_id": location, "in_stock": "20", "allocated": "1"})
	pipeline := create("lead_pipelines", values{"name": unique, "rotten_days": "30"})
	stage := create("lead_pipeline_stages", values{"name": "Open", "lead_pipeline_id": pipeline, "code": "new", "sort_order": "1", "probability": "25"})
	won := create("lead_pipeline_stages", values{"name": "Won", "lead_pipeline_id": pipeline, "code": "won", "sort_order": "2", "probability": "100"})
	attr := create("attributes", values{"name": "Region", "code": unique, "entity_type": "leads", "type": "text", "is_required": "1"})
	source := create("lead_sources", values{"name": "Web"})
	typ := create("lead_types", values{"name": "New"})
	create("workflows", values{"name": unique, "event": "lead.create.after", "contains": "Deal", "task": "Call customer"})
	line := fmt.Sprintf(`[{"product_id":"%s","quantity":"2","price":"49.95","tax_percent":"10"}]`, product)
	lead := create("leads", values{"title": "Deal", "person_id": person, "lead_source_id": source, "lead_type_id": typ, "lead_pipeline_stage_id": stage, "items": line, "attr_" + attr: "North"})
	var n int
	if err = tx.QueryRow("SELECT count(*) FROM lead_activities WHERE lead_id=?", lead).Scan(&n); err != nil || n != 1 {
		t.Fatal("workflow did not link a task", err)
	}
	var leadID int64
	fmt.Sscan(lead, &leadID)
	if call(200, "detail", "leads", obj{"id": leadID})["attr_"+attr] != "North" {
		t.Fatal("attribute not stored")
	}
	create("webhooks", values{"name": "Sales", "entity_type": "lead.update.after", "end_point": "sales"})
	call(200, "move", "leads", obj{"id": leadID, "value": won, "values": values{"lead_value": "172.50", "closed_at": "2026-12-12T12:45"}})
	view := func() obj { return call(200, "leadView", "leads", obj{"id": leadID}) }
	call(200, "leadField", "leads", obj{"id": leadID, "filter": "description", "value": "Demo"})
	call(200, "leadField", "leads", obj{"id": leadID, "filter": "tags", "value": fmt.Sprintf("[\"%s\"]", tag)})
	call(403, "leadField", "leads", obj{"id": leadID, "filter": "user_id", "value": "2"})
	closed := view()["lead"].(obj)
	if closed["description"] != "Demo" || closed["tags"] != fmt.Sprintf("[\"%s\"]", tag) || closed["attr_"+attr] != "North" {
		t.Fatal("quick edit changed other fields")
	}
	if closed["lead_value"] != "172.5000" || closed["closed_at"] != "2026-12-12T12:45:00" {
		t.Fatal("closing details")
	}
	lost := create("lead_pipeline_stages", values{"name": "Lost", "lead_pipeline_id": pipeline, "code": "lost", "sort_order": "3", "probability": "0"})
	call(200, "move", "leads", obj{"id": leadID, "value": lost, "values": values{"lost_reason": "Timing"}})
	if view()["lead"].(obj)["lost_reason"] != "Timing" {
		t.Fatal("lost reason")
	}
	var foreign string
	if err = tx.QueryRow("SELECT id FROM lead_pipeline_stages WHERE lead_pipeline_id<>? LIMIT 1", pipeline).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	call(422, "move", "leads", obj{"id": leadID, "value": foreign})
	if err = crm.ProcessHook(tx, "sales", func(id int64, payload string) error {
		if !strings.Contains(payload, "lead.update.after") {
			t.Fatal("wrong event")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	call(200, "bulkMove", "leads", obj{"ids": []int64{leadID, leadID}, "value": stage})
	activity := create("activities", values{"title": "Call", "participants": fmt.Sprintf("[\"%s\",\"%s\"]", person, person), "product": product, "warehouse": warehouse, "staff": fmt.Sprintf("[\"%d\"]", uid), "type": "call", "lead": lead, "person": person, "schedule_from": "2027-04-15T10:00"})
	if err = tx.QueryRow("SELECT count(*) FROM activity_participants WHERE activity_id=?", activity).Scan(&n); err != nil || n != 2 {
		t.Fatal("participants", n, err)
	}
	quote := create("quotes", values{"subject": "Offer", "person_id": person, "items": line, "discount_percent": "5", "adjustment_amount": "1", "lead": lead})
	link := obj{"id": leadID, "value": quote}
	call(200, "unlinkQuote", "leads", link)
	call(403, "quotePDF", "leads", link)
	call(200, "linkQuote", "leads", link)
	call(200, "linkQuote", "leads", link)
	pdf := call(200, "quotePDF", "leads", link)
	if !strings.HasPrefix(pdf["Content"].(string), "JVBER") {
		t.Fatal("missing PDF")
	}
	var total string
	if err = tx.QueryRow("SELECT grand_total FROM quotes WHERE id=?", quote).Scan(&total); err != nil || total != "105.8950" {
		t.Fatal("quote calculation", total, err)
	}
	template := create("email_templates", values{"name": "Invite", "subject": "Hello", "content": "Body"})
	event := create("marketing_events", values{"name": "Fair", "description": "Test", "date": "2030-01-01"})
	campaign := create("marketing_campaigns", values{"name": "Fair", "subject": "Welcome", "mail_to": email, "marketing_event_id": event, "marketing_template_id": template})
	var campaignID int64
	fmt.Sscan(campaign, &campaignID)
	call(200, "queue", "marketing_campaigns", obj{"id": campaignID})
	call(422, "queue", "marketing_campaigns", obj{"id": campaignID})
	var scheduled int64
	if err = tx.QueryRow("SELECT available_at FROM jobs WHERE queue='mahi.mail' ORDER BY id DESC LIMIT 1").Scan(&scheduled); err != nil || scheduled != 1893456000 {
		t.Fatal("campaign date", scheduled, err)
	}
	draft := create("emails", values{"subject": "Offer", "recipient": email, "reply": "Hello", "quote_id": quote, "lead_id": lead, "filename": "order.txt", "file": "T3JkZXI=", "person_id": person})
	v := view()
	if v["person"].(obj)["name"] != "Buyer" || len(v["quotes"].([]any)) != 1 || len(v["emails"].([]any)) != 1 || len(v["activities"].([]any)) != 2 || len(v["history"].([]any)) < 4 || v["lead"].(obj)["closed_at"] != "" {
		t.Fatal("lead relations")
	}
	var draftID int
	fmt.Sscan(draft, &draftID)
	call(200, "queue", "emails", obj{"id": draftID})
	call(422, "queue", "emails", obj{"id": draftID})
	if err = crm.ProcessMail(tx, func(m crm.Message) error {
		if m.To != email || m.Body != "Hello" || len(m.Files) != 2 || !bytes.HasPrefix(m.Files[0].Content, []byte("%PDF")) || string(m.Files[1].Content) != "Order" {
			t.Fatal("wrong draft")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err = tx.Exec("UPDATE jobs SET available_at=0 WHERE queue='mahi.mail'"); err != nil {
			t.Fatal(err)
		}
		if err = crm.ProcessMail(tx, func(m crm.Message) error { return fmt.Errorf("test failure") }); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.QueryRow("SELECT COUNT(*) FROM failed_jobs WHERE queue='mahi.mail'").Scan(&n); err != nil || n != 1 {
		t.Fatal("dead letter", n, err)
	}
	raw := []byte("From: Contact <buyer" + email + ">\r\nMessage-ID: <" + email + ">\r\nSubject: Welcome\r\nContent-Type: text/plain\r\n\r\nThanks")
	for i := 0; i < 2; i++ {
		if err = crm.ImportMessage(tx, raw); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.QueryRow("SELECT COUNT(*) FROM emails WHERE message_id=? AND person_id=?", email, person).Scan(&n); err != nil || n != 1 {
		t.Fatal("inbox dedup", n, err)
	}
	form := create("web_forms", values{"title": "Enquiry", "submit_button_label": "Send", "submit_success_content": "Thanks", "create_lead": "1"})
	var key string
	if err = tx.QueryRow("SELECT form_id FROM web_forms WHERE id=?", form).Scan(&key); err != nil {
		t.Fatal(err)
	}
	body := url.Values{"name": {"Visitor"}, "email": {"visit" + email}, "attr_" + attr: {"West"}}
	req := httptest.NewRequest("POST", "/", strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, err = crm.SubmitForm(tx, req, key); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow("SELECT COUNT(*) FROM leads WHERE title='Visitor · Enquiry'").Scan(&n); err != nil || n != 1 {
		t.Fatal("public lead", n, err)
	}
	create("core_config", values{"code": "general.test", "value": "enabled"})
	create("workflows", values{"name": "Post removal", "event": "activity.delete.before", "task": "Review removal"})
	var activityID int64
	fmt.Sscan(activity, &activityID)
	call(200, "delete", "activities", obj{"id": activityID})
	if err = tx.QueryRow("SELECT COUNT(*) FROM activities WHERE title='Review removal'").Scan(&n); err != nil || n != 1 {
		t.Fatal("delete event", n, err)
	}
	call(200, "dashboard", "", nil)
	call(200, "import", "persons", obj{"csv": "name,emails\nExample,import" + email + "\n"})
	call(200, "export", "persons", nil)
	call(200, "filter", "persons", obj{"value": "Test", "values": values{"search": "Buyer"}})
	call(422, "delete", "roles", obj{"id": 1})
	call(422, "delete", "users", obj{"id": uid})
	current.Kind = "custom"
	current.Permissions = []string{"leads"}
	current.Visibility = "group"
	fmt.Sscan(other, &current.ID)
	call(403, "list", "users", nil)
	call(404, "leadView", "leads", obj{"id": leadID})
	call(403, "delete", "leads", obj{"id": leadID})
	call(404, "detail", "leads", obj{"id": leadID})
	if _, err = tx.Exec("INSERT INTO user_groups(user_id,group_id) VALUES(?,?)", uid, group); err != nil {
		t.Fatal(err)
	}
	call(200, "detail", "leads", obj{"id": leadID})
	limitedView := view()
	if limitedView["lead"].(obj)["items"] != nil || limitedView["person"] != nil || limitedView["emails"] != nil || limitedView["activities"] != nil || limitedView["quotes"] != nil {
		t.Fatal("restricted lead relations")
	}
	call(403, "move", "leads", obj{"id": leadID, "value": won})
	current.Visibility = "individual"
	call(404, "detail", "leads", obj{"id": leadID})
	current.Permissions = append(current.Permissions, "leads.edit")
	call(404, "bulkMove", "leads", obj{"ids": []int64{leadID}, "value": won})
}
