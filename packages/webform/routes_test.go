package webform

import (
	"bytes"
	"mahi-go-crm/packages/crm"
	"strings"
	"testing"
)

func TestEmbeddedForm(t *testing.T) {
	var page bytes.Buffer
	data := map[string]any{"title": "Sales <team>", "fields": []crm.Field{{Name: "attr_1", Label: "Region", Type: "text"}}}
	if err := publicPage.Execute(&page, data); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Sales &lt;team&gt;", `name="attr_1"`, `name="email"`} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}
