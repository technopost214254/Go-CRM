package crm

import (
	"encoding/csv"
	"io"
	"strings"
	"time"
)

func (s service) dashboard() (any, error) {
	if !s.u.Allows("dashboard") {
		return nil, denied
	}
	result := object{}
	for _, key := range []string{"leads", "activities", "persons", "quotes", "products"} {
		r, _ := Find(key)
		if !r.Can(s.u, "view") {
			continue
		}
		where, args := r.scope(s.u)
		columns := "COUNT(*) AS total"
		switch key {
		case "leads":
			columns += ",COALESCE(SUM(IF(closed_at IS NULL,lead_value,0)),0) AS pipeline,COALESCE(SUM(IF(status=1,lead_value,0)),0) AS won,COUNT(IF(closed_at IS NULL,1,NULL)) AS open_count,COUNT(IF(status=1,1,NULL)) AS wins"
			stages, err := s.rows("SELECT st.name,st.code,p.name pipeline,COUNT(l.id) total,COALESCE(SUM(l.lead_value),0) amount FROM lead_pipeline_stages st JOIN lead_pipelines p ON p.id=st.lead_pipeline_id LEFT JOIN (SELECT * FROM leads WHERE "+where+") l ON l.lead_pipeline_stage_id=st.id GROUP BY st.id,p.id ORDER BY p.id,st.sort_order", args...)
			if err != nil {
				return nil, err
			}
			result["stages"] = stages
			recent, err := s.rows("SELECT title,lead_value,expected_close_date,id FROM leads WHERE "+where+" ORDER BY updated_at DESC,id DESC LIMIT 6", args...)
			if err != nil {
				return nil, err
			}
			result["recent"] = recent
			trend, err := s.rows("SELECT DATE_FORMAT(created_at,'%Y-%m') month,COUNT(*) total,COALESCE(SUM(lead_value),0) amount FROM leads WHERE "+where+" GROUP BY month ORDER BY month DESC LIMIT 12", args...)
			if err != nil {
				return nil, err
			}
			result["trend"] = trend
		case "activities":
			columns += ",COUNT(IF(is_done=0,1,NULL)) AS pending"
			tasks, err := s.rows("SELECT id,title,type,schedule_from FROM activities WHERE "+where+" AND is_done=0 ORDER BY schedule_from IS NULL,schedule_from,id LIMIT 8", args...)
			if err != nil {
				return nil, err
			}
			result["tasks"] = tasks
		case "quotes":
			columns += ",COALESCE(SUM(grand_total),0) AS amount"
		}
		stats, err := s.one("SELECT "+columns+" FROM "+qi(key)+" WHERE "+where, args...)
		if err != nil {
			return nil, err
		}
		result[key] = stats
	}
	return result, nil
}

func safeCell(x string) string {
	if len(x) > 0 && strings.ContainsAny(x[:1], "=+-@\t\r\n") {
		return "'" + x
	}
	return x
}
func (s service) exportCSV(r Resource, c command) (any, error) {
	where, args := s.query(r, c)
	rows, err := s.rows("SELECT "+columns(r)+" FROM "+qi(r.Key)+" WHERE "+where+" ORDER BY id LIMIT 10001", args...)
	if err != nil {
		return nil, err
	}
	if len(rows) > 10000 {
		return nil, problem("Filter to 10,000 rows or fewer before exporting.")
	}
	header := []string{"id"}
	fields, err := s.fields(r)
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if !synthetic(f) || f.Name == "recipient" || strings.HasPrefix(f.Name, "attr_") {
			header = append(header, f.Name)
		}
	}
	if r.Key == "quotes" {
		header = append(header, "grand_total")
	}
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	w.Write(header)
	if len(fields) > len(r.fields()) {
		attrs, err := s.rows("SELECT entity_id,attribute_id,text_value,date_value,boolean_value,float_value FROM attribute_values WHERE entity_type=? AND entity_id IN (SELECT id FROM "+qi(r.Key)+" WHERE "+where+")", append([]any{r.Key}, args...)...)
		if err != nil {
			return nil, err
		}
		byID := map[string]Row{}
		for _, row := range rows {
			byID[row["id"]] = row
		}
		for _, a := range attrs {
			if row := byID[a["entity_id"]]; row != nil {
				for _, col := range attrColumns {
					if a[col] != "" {
						row["attr_"+a["attribute_id"]] = a[col]
					}
				}
			}
		}
	}
	for _, row := range rows {
		normalize(r, row)
		cells := []string{}
		for _, k := range header {
			cells = append(cells, safeCell(row[k]))
		}
		w.Write(cells)
	}
	w.Flush()
	return object{"csv": buf.String()}, w.Error()
}
func (s service) importCSV(r Resource, text string) (any, error) {
	if !r.Can(s.u, "create") || (r.Key != "persons" && r.Key != "leads" && r.Key != "products" && r.Key != "organizations") {
		return nil, denied
	}
	rd := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
	headers, err := rd.Read()
	if err != nil {
		return nil, problem("Missing CSV header.")
	}
	fields, err := s.fields(r)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, f := range fields {
		if !synthetic(f) || strings.HasPrefix(f.Name, "attr_") {
			allowed[f.Name] = true
		}
	}
	for _, k := range headers {
		if !allowed[k] && k != "id" {
			return nil, bad("Unknown column %s.", k)
		}
	}
	count := 0
	for {
		vals, e := rd.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, bad("Invalid CSV at row %d.", count+2)
		}
		if count >= 500 {
			return nil, problem("Import up to 500 rows per file.")
		}
		v := Row{}
		for i, k := range headers {
			v[k] = vals[i]
		}
		if _, e = s.save(r, 0, v); e != nil {
			if p, ok := e.(problem); ok {
				return nil, bad("Row %d. %s", count+2, p)
			}
			return nil, bad("Check linked IDs and unique values at row %d.", count+2)
		}
		count++
	}
	if count == 0 {
		return nil, problem("No rows found.")
	}
	_, err = s.write("imports", 0, object{"state": "completed", "process_in_queue": 0, "type": r.Key, "action": "create", "validation_strategy": "stop", "field_separator": ",", "file_path": "inline.csv", "processed_rows_count": count, "created_at": time.Now().UTC(), "completed_at": time.Now().UTC()})
	return object{"count": count}, err
}
