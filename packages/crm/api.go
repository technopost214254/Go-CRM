package crm

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"mahi-go-crm/packages/user"
)

type Row map[string]string
type object map[string]any
type command struct {
	Action, Resource, Search, Sort, Filter, Value, CSV string
	ID                                                 int64
	Page                                               int
	IDs                                                []int64
	Desc                                               bool
	Values                                             Row
}
type service struct {
	tx *sql.Tx
	u  user.Identity
}
type problem string

func (p problem) Error() string { return string(p) }

const denied = problem("You do not have access to this action.")

func bad(f string, a ...any) error { return problem(fmt.Sprintf(f, a...)) }
func writeError(w http.ResponseWriter, err error) {
	var p problem
	var my *mysql.MySQLError
	status := 422
	switch {
	case errors.Is(err, denied):
		status = 403
		p = denied
	case errors.Is(err, sql.ErrNoRows):
		status = 404
		p = "Record not found."
	case errors.As(err, &p):
	case errors.As(err, &my) && my.Number == 1062:
		p = "This value already exists."
	case errors.As(err, &my) && (my.Number == 1451 || my.Number == 1452):
		p = "Check the linked records first."
	default:
		status = 500
		p = "Could not complete the database operation."
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(object{"error": p})
}

func Serve(w http.ResponseWriter, r *http.Request, pool *sql.DB, accounts user.Accounts, u user.Identity) {
	w.Header().Set("Content-Type", "application/json")
	var c command
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.ID < 0 {
		writeError(w, problem("Invalid request."))
		return
	}
	tx, external := accounts.DB.(*sql.Tx)
	if !external {
		var err error
		tx, err = pool.BeginTx(r.Context(), nil)
		if err != nil {
			writeError(w, err)
			return
		}
		defer tx.Rollback()
	}
	s := service{tx, u}
	result, err := s.do(c)
	if err == nil && !external {
		err = tx.Commit()
	}
	if err != nil {
		writeError(w, err)
		return
	}
	json.NewEncoder(w).Encode(result)
}

func (s service) do(c command) (any, error) {
	switch c.Action {
	case "menu":
		visible := []Resource{}
		for _, r := range catalog {
			if r.Can(s.u, "view") {
				visible = append(visible, r)
			}
		}
		return object{"resources": visible, "dashboard": s.u.Allows("dashboard"), "admin": s.u.Kind == "all", "id": s.u.ID}, nil
	case "dashboard":
		return s.dashboard()
	case "profile":
		return s.profile(c.Values)
	}
	r, ok := Find(c.Resource)
	if !ok || !r.Can(s.u, "view") {
		return nil, denied
	}
	switch c.Action {
	case "linkQuote", "unlinkQuote", "quotePDF":
		return s.leadQuote(c)
	case "quoteOptions":
		if r.Key != "quotes" || !r.Can(s.u, "edit") {
			return nil, denied
		}
		scope, args := r.scope(s.u)
		rows, err := s.rows("SELECT id,subject FROM quotes WHERE "+scope+" ORDER BY id DESC", args...)
		return object{"rows": rows}, err
	case "leadField":
		return object{}, s.leadField(r, c)
	case "leadView":
		if r.Key != "leads" {
			return nil, denied
		}
		return s.leadView(c.ID)
	case "unlinkMail":
		if r.Key != "leads" || s.u.Kind != "all" {
			return nil, denied
		}
		if _, err := s.record(r, c.ID); err != nil {
			return nil, err
		}
		_, err := s.tx.Exec("UPDATE emails SET lead_id=NULL WHERE id=? AND lead_id=?", c.Value, c.ID)
		return object{}, err
	case "editor":
		return s.editor(r)
	case "list":
		return s.list(r, c)
	case "download", "detach":
		return s.file(r, c)
	case "detail":
		return s.detail(r, c.ID)
	case "save":
		action := "create"
		if c.ID != 0 {
			action = "edit"
		}
		if !r.Can(s.u, action) {
			return nil, denied
		}
		if c.Values == nil {
			return nil, problem("Missing form data.")
		}
		id, err := s.save(r, c.ID, c.Values)
		return object{"id": id}, err
	case "delete":
		if !r.Can(s.u, "delete") {
			return nil, denied
		}
		return object{}, s.remove(r, c.ID)
	case "filter":
		if strings.TrimSpace(c.Value) == "" {
			return nil, problem("Enter a filter name.")
		}
		_, err := s.tx.Exec("INSERT INTO datagrid_saved_filters(user_id,name,src,applied,created_at) VALUES(?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE applied=?,updated_at=NOW()", s.u.ID, c.Value, r.Key, asJSON(c.Values), asJSON(c.Values))
		return object{}, err
	case "unfilter":
		_, err := s.tx.Exec("DELETE FROM datagrid_saved_filters WHERE user_id=? AND src=? AND id=?", s.u.ID, r.Key, c.ID)
		return object{}, err
	case "import":
		return s.importCSV(r, c.CSV)
	case "export":
		return s.exportCSV(r, c)
	case "bulkMove":
		if r.Key != "leads" || !r.Can(s.u, "edit") || len(c.IDs) == 0 || len(c.IDs) > 50 {
			return nil, denied
		}
		seen := map[int64]bool{}
		for _, id := range c.IDs {
			if seen[id] {
				continue
			}
			seen[id] = true
			c.ID = id
			if err := s.move(r, c); err != nil {
				return nil, err
			}
		}
		return object{"count": len(seen)}, nil
	case "move":
		return object{}, s.move(r, c)
	case "queue":
		return object{}, s.queue(r, c)
	}
	return nil, denied
}

func asJSON(v any) string   { b, _ := json.Marshal(v); return string(b) }
func qi(name string) string { return "`" + name + "`" }
func idstr(id int64) string { return strconv.FormatInt(id, 10) }
func (s service) rows(stmt string, args ...any) ([]Row, error) {
	rs, err := s.tx.Query(stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	cols, err := rs.Columns()
	if err != nil {
		return nil, err
	}
	out := []Row{}
	for rs.Next() {
		values := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range cols {
			ptr[i] = &values[i]
		}
		if err := rs.Scan(ptr...); err != nil {
			return nil, err
		}
		row := Row{}
		for i, k := range cols {
			switch v := values[i].(type) {
			case nil:
				row[k] = ""
			case time.Time:
				row[k] = v.Format("2006-01-02T15:04:05")
			case []byte:
				row[k] = string(v)
			default:
				row[k] = fmt.Sprint(v)
			}
		}
		out = append(out, row)
	}
	return out, rs.Err()
}

func (s service) one(q string, args ...any) (Row, error) {
	rows, err := s.rows(q, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, sql.ErrNoRows
	}
	return rows[0], nil
}
func (s service) record(r Resource, id int64) (Row, error) {
	where, args := r.scope(s.u)
	return s.one("SELECT "+columns(r)+" FROM "+qi(r.Key)+" WHERE "+where+" AND id=? FOR UPDATE", append(args, id)...)
}
func columns(r Resource) string {
	if r.Key == "users" {
		return "id,name,email,status,role_id,view_permission,created_at,updated_at"
	}
	return "*"
}
func (s service) fields(r Resource) ([]Field, error) {
	fields := r.fields()
	attrs, err := s.rows("SELECT id,name,type,is_required FROM attributes WHERE entity_type=? AND is_user_defined=1 ORDER BY sort_order,id", r.Key)
	if err != nil {
		return nil, err
	}
	for _, a := range attrs {
		kind := a["type"]
		if kind == "boolean" {
			kind = "check"
		} else if kind == "price" {
			kind = "money"
		}
		fields = append(fields, Field{"attr_" + a["id"], kind, a["name"], a["is_required"] == "1"})
	}
	return fields, nil
}
func synthetic(f Field) bool {
	switch f.Type {
	case "items", "tags", "groups", "linkLead", "linkPerson", "linkProduct", "linkWarehouse", "staff", "participants", "password":
		return true
	}
	return strings.HasPrefix(f.Name, "attr_") || f.Name == "task" || f.Name == "contains" || f.Name == "recipient"
}
func real(r Resource, key string) bool {
	if key == "id" || key == "grand_total" && r.Key == "quotes" {
		return true
	}
	for _, f := range r.fields() {
		if f.Name == key && !synthetic(f) {
			return true
		}
	}
	return false
}
func (s service) query(r Resource, c command) (string, []any) {
	where, args := r.scope(s.u)
	if c.Search != "" {
		parts := []string{}
		for _, f := range r.fields() {
			if !synthetic(f) && (f.Type == "text" || f.Type == "email" || f.Type == "emails" || f.Type == "phones" || f.Type == "textarea" || f.Type == "sku") {
				parts = append(parts, qi(f.Name)+" LIKE ?")
				args = append(args, "%"+c.Search+"%")
			}
		}
		if len(parts) > 0 {
			where += " AND (" + strings.Join(parts, " OR ") + ")"
		}
	}
	if real(r, c.Filter) && c.Value != "" {
		where += " AND " + qi(c.Filter) + "=?"
		args = append(args, c.Value)
	}
	return where, args
}
func (s service) list(r Resource, c command) (any, error) {
	where, args := s.query(r, c)
	from := " FROM " + qi(r.Key) + " WHERE " + where
	var total int
	if err := s.tx.QueryRow("SELECT COUNT(*)"+from, args...).Scan(&total); err != nil {
		return nil, err
	}
	if !real(r, c.Sort) {
		c.Sort = "id"
		c.Desc = true
	}
	order := " ORDER BY " + qi(c.Sort)
	if c.Desc {
		order += " DESC"
	}
	if c.Page < 1 || c.Page > 1000000 {
		c.Page = 1
	}
	rows, err := s.rows("SELECT "+columns(r)+from+order+" LIMIT 50 OFFSET ?", append(args, (c.Page-1)*50)...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		normalize(r, row)
	}
	filters, err := s.rows("SELECT id,name,applied FROM datagrid_saved_filters WHERE user_id=? AND src=? ORDER BY name", s.u.ID, r.Key)
	if err != nil {
		return nil, err
	}
	result, err := s.editor(r)
	if err != nil {
		return nil, err
	}
	result["rows"] = rows
	result["total"] = total
	result["filters"] = filters
	return result, nil
}

func (s service) editor(r Resource) (object, error) {
	fields, err := s.fields(r)
	if err != nil {
		return nil, err
	}
	if r.Owned && s.u.Kind == "all" {
		fields = append(fields, Field{"user_id", "@users", "Owner", false})
	}
	opts := map[string][]Row{}
	for _, f := range fields {
		key := strings.TrimPrefix(f.Type, "@")
		switch key {
		case "linkLead":
			key = "leads"
		case "staff":
			key = "users"
		case "linkProduct":
			key = "products"
		case "linkWarehouse":
			key = "warehouses"
		case "linkPerson", "participants":
			key = "persons"
		case "items":
			key = "products"
		}
		ref, ok := Find(key)
		if !ok || !ref.lookup(s.u) {
			continue
		}
		scope, a := ref.scope(s.u)
		extra := ""
		sort := "label"
		switch key {
		case "lead_pipeline_stages":
			extra = ",code,lead_pipeline_id"
			sort = "lead_pipeline_id,sort_order"
		case "tags":
			extra = ",color"
		case "products":
			extra = ",price,sku"
		case "warehouse_locations":
			extra = ",warehouse_id"
		}
		opts[key], err = s.rows("SELECT id,"+qi(ref.Label())+" AS label"+extra+" FROM "+qi(key)+" WHERE "+scope+" ORDER BY "+sort, a...)
		if err != nil {
			return nil, err
		}
	}
	result := object{"fields": fields, "options": opts, "create": r.Can(s.u, "create"), "edit": r.Can(s.u, "edit"), "delete": r.Can(s.u, "delete")}
	if r.Key == "leads" {
		result["pipelines"], err = s.rows("SELECT id,name FROM lead_pipelines ORDER BY is_default DESC,id")
	}
	return result, err
}
