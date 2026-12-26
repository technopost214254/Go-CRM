package seeders

import "database/sql"

func InitialPipeline(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM lead_pipelines").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	res, err := tx.Exec("INSERT INTO lead_pipelines (name,is_default,created_at,updated_at) VALUES ('Sales',1,NOW(),NOW())")
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for i, s := range []struct {
		code, name string
		chance     int
	}{{"new", "New", 100}, {"follow-up", "Follow-up", 100}, {"prospect", "Prospect", 100}, {"negotiation", "Negotiation", 100}, {"won", "Won", 100}, {"lost", "Lost", 0}} {
		if _, err = tx.Exec("INSERT INTO lead_pipeline_stages (lead_pipeline_id,code,name,probability,sort_order) VALUES(?,?,?,?,?)", id, s.code, s.name, s.chance, i+1); err != nil {
			return err
		}
	}
	return tx.Commit()
}
