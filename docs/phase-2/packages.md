# Package map

Each row lists the other Webkul namespaces referenced in PHP imports or fully qualified names under src. Views and database files are excluded from dependency scanning. These references include optional integrations and omit dynamic resolution. Table ownership follows the original creation migration.

| Package | Source dependencies | Tables |
|---|---|---|
| Activity | Attribute, Contact, Core, Lead, Product, User, Warehouse | activities, activity_files, activity_participants |
| Admin | Activity, Attribute, Automation, Contact, Core, DataGrid, DataTransfer, Email, EmailTemplate, Lead, Marketing, Product, Quote, Tag, User, Warehouse, WebForm | — |
| Attribute | Activity, Core | attribute_options, attribute_values, attributes |
| Automation | Activity, Admin, Attribute, Contact, Core, EmailTemplate, Lead, Quote, Tag | webhooks, workflows |
| Contact | Activity, Attribute, Core, Lead, Tag, User | organizations, person_activities, person_tags, persons |
| Core | Admin, Attribute, Automation, Contact, DataGrid, DataTransfer, Email, EmailTemplate, Lead, Product, Quote, Tag, User, Warehouse, WebForm | core_config, countries, country_states |
| DataGrid | Core | datagrid_saved_filters |
| DataTransfer | Attribute, Contact, Core, Lead, Product | import_batches, imports |
| Email | Contact, Core, Lead, Tag | email_attachments, email_tags, emails |
| EmailTemplate | Core | email_templates |
| Installer | Core, User | — |
| Lead | Activity, Admin, Attribute, Contact, Core, Email, Product, Quote, Tag, User | lead_activities, lead_pipeline_stages, lead_pipelines, lead_products, lead_quotes, lead_sources, lead_stages, lead_tags, lead_types, leads |
| Marketing | Contact, Core, EmailTemplate | marketing_campaigns, marketing_events |
| Product | Activity, Attribute, Core, Tag, Warehouse | product_activities, product_inventories, product_tags, products |
| Quote | Attribute, Contact, Core, Lead, Product, User | quote_items, quotes |
| Report | Contact, Lead, Quote | reports |
| Tag | Core, User | tags |
| User | Core | groups, roles, user_groups, user_password_resets, users |
| Warehouse | Activity, Attribute, Core, Tag | warehouse_activities, warehouse_locations, warehouse_tags, warehouses |
| WebForm | Attribute, Contact, Core, DataGrid, Lead | web_form_attributes, web_forms |
