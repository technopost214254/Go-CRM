package crm

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func normalize(r Resource, row Row) {
	for _, f := range r.fields() {
		x := row[f.Name]
		switch f.Type {
		case "emails", "phones":
			var values []Row
			if json.Unmarshal([]byte(x), &values) == nil && len(values) > 0 {
				row[f.Name] = values[0]["value"]
			}
		case "address":
			var addr Row
			if json.Unmarshal([]byte(x), &addr) == nil {
				row[f.Name] = addr["address"]
			}
		case "date":
			if len(x) > 10 {
				row[f.Name] = x[:10]
			}
		case "datetime-local":
			if len(x) > 16 {
				row[f.Name] = x[:16]
			}
		}
	}
	if r.Key == "emails" {
		var to []string
		if json.Unmarshal([]byte(row["reply_to"]), &to) == nil && len(to) > 0 {
			row["recipient"] = to[0]
		}
	}
	if r.Key == "workflows" {
		for _, k := range []string{"conditions", "actions"} {
			var x Row
			if json.Unmarshal([]byte(row[k]), &x) == nil {
				row["task"] += x["task"]
				row["contains"] += x["contains"]
			}
		}
	}
}

type link struct {
	field, table, local, foreign, target string
	multi                                bool
}

func links(k string) []link {
	switch k {
	case "users":
		return []link{{"groups", "user_groups", "user_id", "group_id", "groups", true}}
	case "activities":
		return []link{{"lead", "lead_activities", "activity_id", "lead_id", "leads", false}, {"staff", "activity_participants", "activity_id", "user_id", "users", true},
			{"participants", "activity_participants", "activity_id", "person_id", "persons", true},
			{"product", "product_activities", "activity_id", "product_id", "products", false},
			{"warehouse", "warehouse_activities", "activity_id", "warehouse_id", "warehouses", false},
			{"person", "person_activities", "activity_id", "person_id", "persons", false}}
	case "quotes":
		return []link{{"lead", "lead_quotes", "quote_id", "lead_id", "leads", false}}
	case "persons", "products", "leads", "warehouses":
		name := strings.TrimSuffix(k, "s")
		return []link{{"tags", name + "_tags", name + "_id", "tag_id", "tags", true}}
	}
	return nil
}

var attrColumns = map[string]string{"text": "text_value", "textarea": "text_value", "date": "date_value", "check": "boolean_value", "money": "float_value"}

func (s service) detail(r Resource, id int64) (Row, error) {
	row, err := s.record(r, id)
	if err != nil {
		return nil, err
	}
	normalize(r, row)
	if col := fileColumn(r.Key); col != "" {
		fs, e := s.rows("SELECT id,name FROM mahi_files WHERE "+col+"=? ORDER BY id", id)
		if e != nil {
			return nil, e
		}
		row["files"] = asJSON(fs)
	}
	for _, l := range links(r.Key) {
		target, _ := Find(l.target)
		if !target.lookup(s.u) {
			continue
		}
		scope, args := target.scope(s.u)
		result, e := s.rows("SELECT id FROM "+qi(target.Key)+" WHERE "+scope+" AND id IN (SELECT "+l.foreign+" FROM "+l.table+" WHERE "+l.local+"=?)", append(args, id)...)
		if e != nil {
			return nil, e
		}
		ids := []string{}
		for _, v := range result {
			ids = append(ids, v["id"])
		}
		if l.multi {
			row[l.field] = asJSON(ids)
		} else if len(ids) > 0 {
			row[l.field] = ids[0]
		}
	}
	attrs, e := s.rows("SELECT * FROM attribute_values WHERE entity_type=? AND entity_id=?", r.Key, id)
	if e != nil {
		return nil, e
	}
	for _, a := range attrs {
		for _, col := range attrColumns {
			if a[col] != "" {
				row["attr_"+a["attribute_id"]] = a[col]
			}
		}
	}
	if r.Key == "leads" && !s.u.Allows("products") {
		return row, nil
	}
	if r.Key == "quotes" || r.Key == "leads" {
		q := "SELECT product_id,quantity,price,tax_percent FROM quote_items WHERE quote_id=? ORDER BY id"
		if r.Key == "leads" {
			q = "SELECT product_id,quantity,price FROM lead_products WHERE lead_id=? ORDER BY id"
		}
		items, e := s.rows(q, id)
		if e != nil {
			return nil, e
		}
		row["items"] = asJSON(items)
	}
	return row, nil
}

func (s service) relations(r Resource, id int64, v Row, fields []Field, attrs object) error {
	if err := s.saveLinks(r, id, v); err != nil {
		return err
	}
	for _, f := range fields {
		value, ok := attrs[f.Name]
		if !ok {
			continue
		}
		col, ok := attrColumns[f.Type]
		if !ok {
			return problem("Unsupported custom field.")
		}
		attr := strings.TrimPrefix(f.Name, "attr_")
		if _, err := s.tx.Exec("DELETE FROM attribute_values WHERE entity_type=? AND entity_id=? AND attribute_id=?", r.Key, id, attr); err != nil {
			return err
		}
		if value != nil {
			if _, err := s.tx.Exec("INSERT INTO attribute_values(entity_type,entity_id,attribute_id,"+col+") VALUES(?,?,?,?)", r.Key, id, attr, value); err != nil {
				return err
			}
		}
	}
	if r.Key == "leads" && !s.u.Allows("products") {
		return nil
	}
	if r.Key == "quotes" || r.Key == "leads" {
		return s.lines(r, id, v)
	}
	return nil
}

func (s service) lines(r Resource, id int64, v Row) error {
	var items []Row
	if v["items"] != "" && json.Unmarshal([]byte(v["items"]), &items) != nil {
		return problem("Invalid line items.")
	}
	quote := r.Key == "quotes"
	if quote && len(items) == 0 {
		return problem("Add a product to the quote.")
	}
	if len(items) > 200 {
		return problem("Too many items.")
	}
	table, col := "lead_products", "lead_id"
	if quote {
		table, col = "quote_items", "quote_id"
	}
	if _, err := s.tx.Exec("DELETE FROM "+table+" WHERE "+col+"=?", id); err != nil {
		return err
	}
	subtotal, tax := decimal.Zero, decimal.Zero
	hundred := decimal.NewFromInt(100)
	for _, line := range items {
		prod, err := s.ref("products", line["product_id"])
		if err != nil {
			return err
		}
		qty, err := strconv.ParseInt(line["quantity"], 10, 32)
		if err != nil || qty <= 0 {
			return problem("Quantity must be a positive whole number.")
		}
		raw := line["price"]
		if raw == "" {
			raw = prod["price"]
		}
		price, err := amount(raw)
		if err != nil || price.IsNegative() {
			return problem("Invalid price.")
		}
		base := price.Mul(decimal.NewFromInt(qty))
		subtotal = subtotal.Add(base)
		data := object{col: id, "product_id": prod["id"], "quantity": qty, "price": price.String(), "created_at": time.Now().UTC()}
		if quote {
			pct, err := amount(line["tax_percent"])
			if err != nil || pct.IsNegative() || pct.GreaterThan(hundred) {
				return problem("Tax must be between 0 and 100.")
			}
			t := base.Mul(pct).Div(hundred).Round(4)
			tax = tax.Add(t)
			data["sku"] = prod["sku"]
			data["name"] = prod["name"]
			data["tax_percent"] = pct.String()
			data["tax_amount"] = t.String()
			data["total"] = base.Add(t).String()
		} else {
			data["amount"] = base.String()
		}
		if _, err = s.write(table, 0, data); err != nil {
			return err
		}
	}
	if quote {
		pct, _ := amount(v["discount_percent"])
		adj, _ := amount(v["adjustment_amount"])
		discount := subtotal.Mul(pct).Div(hundred).Round(4)
		total := subtotal.Sub(discount).Add(tax).Add(adj)
		if total.IsNegative() {
			return problem("Quote total cannot be negative.")
		}
		_, err := s.write("quotes", id, object{"sub_total": subtotal.String(), "discount_amount": discount.String(), "tax_amount": tax.String(), "grand_total": total.String()})
		return err
	}
	if len(items) > 0 {
		_, err := s.tx.Exec("UPDATE leads SET lead_value=? WHERE id=? AND (status<>1 OR status IS NULL OR lead_value IS NULL)", subtotal.String(), id)
		return err
	}
	return nil
}

func (s service) saveLinks(r Resource, id int64, v Row) error {
	for _, l := range links(r.Key) {
		target, _ := Find(l.target)
		if !target.lookup(s.u) {
			continue
		}
		scope, args := target.scope(s.u)
		// A quote may also be linked to other leads. Preserve those links when editing it.
		if r.Key == "quotes" && v["lead"] != "" {
			var linked bool
			if err := s.tx.QueryRow("SELECT EXISTS(SELECT 1 FROM lead_quotes WHERE quote_id=? AND lead_id=?)", id, v["lead"]).Scan(&linked); err != nil {
				return err
			}
			if linked {
				continue
			}
		}
		_, err := s.tx.Exec("DELETE FROM "+l.table+" WHERE "+l.local+"=? AND "+l.foreign+" IN (SELECT id FROM "+qi(target.Key)+" WHERE "+scope+")", append([]any{id}, args...)...)
		if err != nil {
			return err
		}
		raw := v[l.field]
		if raw == "" {
			continue
		}
		ids := []string{raw}
		if l.multi && json.Unmarshal([]byte(raw), &ids) != nil {
			return problem("Invalid selection.")
		}
		seen := map[string]bool{}
		for _, ref := range ids {
			if seen[ref] {
				continue
			}
			seen[ref] = true
			if _, err = s.ref(l.target, ref); err != nil {
				return err
			}
			if _, err = s.tx.Exec("INSERT INTO "+l.table+" ("+l.local+","+l.foreign+") VALUES (?,?)", id, ref); err != nil {
				return err
			}
		}
	}
	return nil
}
