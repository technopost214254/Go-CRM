package crm

import (
	"bytes"
	"fmt"
	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/goregular"
)

func (s service) leadQuote(c command) (Attachment, error) {
	leads, _ := Find("leads")
	quotes, _ := Find("quotes")
	if c.Resource != "leads" || !quotes.Can(s.u, "view") {
		return Attachment{}, denied
	}
	if _, err := s.record(leads, c.ID); err != nil {
		return Attachment{}, err
	}
	q, err := s.ref("quotes", c.Value)
	if err != nil {
		return Attachment{}, err
	}
	var linked bool
	if err = s.tx.QueryRow("SELECT EXISTS(SELECT 1 FROM lead_quotes WHERE lead_id=? AND quote_id=?)", c.ID, q["id"]).Scan(&linked); err != nil {
		return Attachment{}, err
	}
	if c.Action == "quotePDF" {
		if !linked {
			return Attachment{}, denied
		}
		items, err := s.rows("SELECT name,quantity,price,tax_percent,total FROM quote_items WHERE quote_id=? ORDER BY id", q["id"])
		if err != nil {
			return Attachment{}, err
		}
		return quotePDF(q, items)
	}
	if !leads.Can(s.u, "edit") || !quotes.Can(s.u, "edit") {
		return Attachment{}, denied
	}
	if c.Action == "linkQuote" && !linked {
		_, err = s.tx.Exec("INSERT INTO lead_quotes(lead_id,quote_id) VALUES(?,?)", c.ID, q["id"])
	}
	if c.Action == "unlinkQuote" {
		_, err = s.tx.Exec("DELETE FROM lead_quotes WHERE lead_id=? AND quote_id=?", c.ID, q["id"])
	}
	return Attachment{}, err
}

func quotePDF(q Row, items []Row) (Attachment, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(18, 18, 18)
	doc.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	doc.AddPage()
	doc.SetTextColor(3, 105, 161)
	doc.SetFont("Go", "", 18)
	doc.MultiCell(0, 10, "Quote #"+q["id"]+"   "+q["subject"], "", "L", false)
	doc.SetFont("Go", "", 11)
	doc.SetTextColor(30, 41, 59)
	if q["expired_at"] != "" {
		doc.CellFormat(0, 9, "Valid until "+q["expired_at"][:10], "", 1, "L", false, 0, "")
	}
	doc.MultiCell(0, 6, q["description"], "", "L", false)
	doc.Ln(6)
	for _, item := range items {
		doc.MultiCell(0, 7, item["name"], "", "L", false)
		detail := fmt.Sprintf("%s × %s     Tax %s%%     Total %s", item["quantity"], item["price"], item["tax_percent"], item["total"])
		doc.CellFormat(0, 8, detail, "B", 1, "R", false, 0, "")
	}
	doc.Ln(6)
	for _, line := range []struct{ label, key string }{
		{"Subtotal", "sub_total"}, {"Discount", "discount_amount"}, {"Tax", "tax_amount"}, {"Adjustment", "adjustment_amount"}, {"Total", "grand_total"},
	} {
		doc.CellFormat(0, 8, line.label+"     "+q[line.key], "", 1, "R", false, 0, "")
	}
	var buf bytes.Buffer
	err := doc.Output(&buf)
	return Attachment{Name: "quote-" + q["id"] + ".pdf", Content: buf.Bytes()}, err
}
