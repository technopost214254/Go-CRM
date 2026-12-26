package crm

import (
	"mahi-go-crm/packages/user"
	"strings"
)

// Descriptors are the allowlist for writable fields, joins and route names.
// A leading @ selects another resource. ! marks a required value.
type Resource struct {
	Key, Title, Path, Access, Fields string
	Owned                            bool
}

const events = "lead.create.after|lead.update.after|lead.delete.before|activity.create.after|activity.update.after|activity.delete.before|contacts.person.create.after|contacts.person.update.after|contacts.person.delete.before|quote.create.after|quote.update.after|quote.delete.before"

var catalog = []Resource{
	{"leads", "Leads", "leads", "leads", "title! lead_value:money person_id:@persons lead_pipeline_stage_id:@lead_pipeline_stages! expected_close_date:date lead_source_id:@lead_sources lead_type_id:@lead_types description:textarea lost_reason tags:tags items:items", true},
	{"persons", "People", "contacts/persons", "contacts", "name! emails:emails! contact_numbers:phones organization_id:@organizations job_title tags:tags", true},
	{"organizations", "Organizations", "contacts/organizations", "contacts", "name! address:address", true},
	{"activities", "Activities", "activities", "activities", "title! type:call|meeting|lunch|task|note|file! schedule_from:datetime-local schedule_to:datetime-local is_done:check location comment:textarea lead:linkLead person:linkPerson product:linkProduct warehouse:linkWarehouse participants:participants staff:staff", true},
	{"quotes", "Quotes", "quotes", "quotes", "subject! person_id:@persons! expired_at:date discount_percent:percent adjustment_amount:adjust description:textarea billing_address:address shipping_address:address lead:linkLead items:items!", true},
	{"products", "Products", "products", "products", "name! sku! price:money! quantity:integer description:textarea tags:tags", false},
	{"warehouses", "Warehouses", "settings/warehouses", "warehouses", "name! contact_name! contact_emails:emails! contact_numbers:phones! contact_address:address! description:textarea tags:tags", false},
	{"warehouse_locations", "Locations", "settings/locations", "warehouses", "name! warehouse_id:@warehouses!", false},
	{"product_inventories", "Inventory", "inventory", "warehouses", "product_id:@products! warehouse_id:@warehouses! warehouse_location_id:@warehouse_locations in_stock:integer! allocated:integer!", false},
	{"emails", "Mail", "mail/inbox", "mail", "subject! recipient:email! reply:textarea! person_id:@persons lead_id:@leads", false},
	{"email_templates", "Templates", "settings/email-templates", "marketing", "name! subject! content:textarea!", false},
	{"marketing_events", "Events", "settings/marketing/events", "marketing", "name! date:date! description:textarea!", false},
	{"marketing_campaigns", "Campaigns", "settings/marketing/campaigns", "marketing", "name! subject! marketing_template_id:@email_templates! marketing_event_id:@marketing_events mail_to:email!", false},
	{"web_forms", "Web forms", "settings/web-forms", "admin", "title! description:textarea submit_button_label! submit_success_content! create_lead:check", false},
	{"webhooks", "Webhooks", "settings/webhooks", "admin", "name! entity_type:" + events + "! end_point! description:textarea", false},
	{"workflows", "Workflows", "settings/workflows", "admin", "name! event:" + events + "! contains task!", false},
	{"lead_pipelines", "Pipelines", "settings/pipelines", "admin", "name! rotten_days:integer!", false},
	{"lead_pipeline_stages", "Stages", "settings/stages", "admin", "name! code! lead_pipeline_id:@lead_pipelines! sort_order:integer! probability:integer!", false},
	{"lead_sources", "Sources", "settings/sources", "admin", "name!", false},
	{"lead_types", "Lead types", "settings/types", "admin", "name!", false},
	{"tags", "Tags", "settings/tags", "tags", "name! color:color", true},
	{"attributes", "Custom fields", "settings/attributes", "admin", "name! code! entity_type:leads|persons|organizations|products|quotes|warehouses! type:text|textarea|date|boolean|price! is_required:check", false},
	{"users", "Users", "settings/users", "admin", "name! email:email! role_id:@roles! view_permission:global|group|individual! status:check groups:groups password:password", false},
	{"groups", "Groups", "settings/groups", "admin", "name! description:textarea", false},
	{"roles", "Roles", "settings/roles", "admin", "name! description:textarea permission_type:custom|all! permissions:permissions", false},
	{"core_config", "Configuration", "configuration", "admin", "code! value:textarea!", false},
}

func Find(key string) (Resource, bool) {
	for _, r := range catalog {
		if r.Key == key {
			return r, true
		}
	}
	return Resource{}, false
}
func (r Resource) PathURL() string { return "/admin/" + r.Path }
func (r Resource) Can(u user.Identity, action string) bool {
	if !u.Active {
		return false
	}
	if u.Kind == "all" {
		return true
	}
	if r.Access == "admin" || r.Key == "emails" || r.Access == "marketing" {
		return false
	}
	if !u.Allows(r.Access) {
		return false
	}
	return action == "view" || u.Allows(r.Access+"."+action)
}

type Field struct {
	Name, Type, Label string
	Required          bool
}

func (r Resource) fields() []Field {
	var list []Field
	for _, def := range strings.Fields(r.Fields) {
		name, kind, _ := strings.Cut(strings.TrimSuffix(def, "!"), ":")
		if kind == "" {
			kind = "text"
		}
		list = append(list, Field{name, kind, "", strings.HasSuffix(def, "!")})
	}
	return list
}
func (r Resource) Label() string { return r.fields()[0].Name }
func (r Resource) scope(u user.Identity) (string, []any) {
	if !r.Owned || u.Visibility == "global" {
		return "1=1", nil
	}
	if u.Visibility == "group" {
		return "(user_id=? OR user_id IN (SELECT b.user_id FROM user_groups a JOIN user_groups b ON a.group_id=b.group_id WHERE a.user_id=?))", []any{u.ID, u.ID}
	}
	return "user_id=?", []any{u.ID}
}
func (r Resource) lookup(u user.Identity) bool {
	return r.Can(u, "view") || (u.Allows("leads") && (r.Key == "lead_pipeline_stages" || r.Key == "lead_sources" || r.Key == "lead_types" || r.Key == "lead_pipelines"))
}
