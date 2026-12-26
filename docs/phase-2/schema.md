# MySQL schema snapshot

58 tables, 420 columns, 60 foreign key column mappings, 127 indexes. 86 recorded migrations and 86 migration files.

Read from local metadata and migration names in a read-only transaction. No CRM records, default values or connection settings are included. Source hints use literal Schema::create calls. Renamed tables require tracing the migrations. This is a comparison reference, not executable DDL.

## Source files without a matching migration record

None.

## Recorded names without a matching source file

None.

## activities

Activity · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `title` `varchar(255)` nullable, `type` `varchar(255)`, `comment` `text` nullable, `additional` `json` nullable, `schedule_from` `datetime` nullable, `schedule_to` `datetime` nullable, `is_done` `tinyint(1)`, `user_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `location` `varchar(255)` nullable

- Index `activities_user_id_foreign (user_id)`
- Index `unique PRIMARY (id)`
- `user_id → users.id` (delete CASCADE, update NO ACTION)

## activity_files

Activity · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `path` `varchar(255)`, `activity_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `activity_files_activity_id_foreign (activity_id)`
- Index `unique PRIMARY (id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)

## activity_participants

Activity · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `activity_id` `int unsigned`, `user_id` `int unsigned` nullable, `person_id` `int unsigned` nullable

- Index `activity_participants_activity_id_foreign (activity_id)`
- Index `activity_participants_person_id_foreign (person_id)`
- Index `activity_participants_user_id_foreign (user_id)`
- Index `unique PRIMARY (id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)
- `person_id → persons.id` (delete CASCADE, update NO ACTION)
- `user_id → users.id` (delete CASCADE, update NO ACTION)

## attribute_options

Attribute · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)` nullable, `sort_order` `int` nullable, `attribute_id` `int unsigned`

- Index `attribute_options_attribute_id_foreign (attribute_id)`
- Index `unique PRIMARY (id)`
- `attribute_id → attributes.id` (delete CASCADE, update NO ACTION)

## attribute_values

Attribute · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `entity_type` `varchar(255)`, `text_value` `text` nullable, `boolean_value` `tinyint(1)` nullable, `integer_value` `int` nullable, `float_value` `double` nullable, `datetime_value` `datetime` nullable, `date_value` `date` nullable, `json_value` `json` nullable, `entity_id` `int unsigned`, `attribute_id` `int unsigned`, `unique_id` `varchar(255)` nullable

- Index `attribute_values_attribute_id_foreign (attribute_id)`
- Index `unique attribute_values_unique_id_unique (unique_id)`
- Index `unique entity_type_attribute_value_index_unique (entity_type, entity_id, attribute_id)`
- Index `unique PRIMARY (id)`
- `attribute_id → attributes.id` (delete CASCADE, update NO ACTION)

## attributes

Attribute · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `code` `varchar(255)`, `name` `varchar(255)`, `type` `varchar(255)`, `lookup_type` `varchar(255)` nullable, `entity_type` `varchar(255)`, `sort_order` `int` nullable, `validation` `varchar(255)` nullable, `is_required` `tinyint(1)`, `is_unique` `tinyint(1)`, `quick_add` `tinyint(1)`, `is_user_defined` `tinyint(1)`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique attributes_code_entity_type_unique (code, entity_type)`
- Index `unique PRIMARY (id)`

## core_config

Core · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `code` `varchar(255)`, `value` `text`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## countries

Core · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `code` `varchar(255)`, `name` `varchar(255)`

- Index `unique PRIMARY (id)`

## country_states

Core · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `country_code` `varchar(255)`, `code` `varchar(255)`, `name` `varchar(255)`, `country_id` `int unsigned`

- Index `country_states_country_id_foreign (country_id)`
- Index `unique PRIMARY (id)`
- `country_id → countries.id` (delete CASCADE, update NO ACTION)

## datagrid_saved_filters

DataGrid · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `user_id` `int unsigned`, `name` `varchar(255)`, `src` `varchar(255)`, `applied` `json`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique datagrid_saved_filters_user_id_name_src_unique (user_id, name, src)`
- Index `unique PRIMARY (id)`

## email_attachments

Email · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)` nullable, `path` `varchar(255)`, `size` `int` nullable, `content_type` `varchar(255)` nullable, `content_id` `varchar(255)` nullable, `email_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `email_attachments_email_id_foreign (email_id)`
- Index `unique PRIMARY (id)`
- `email_id → emails.id` (delete CASCADE, update NO ACTION)

## email_tags

Email · InnoDB · utf8mb4_unicode_ci

`tag_id` `int unsigned`, `email_id` `int unsigned`

- Index `email_tags_email_id_foreign (email_id)`
- Index `email_tags_tag_id_foreign (tag_id)`
- `email_id → emails.id` (delete CASCADE, update NO ACTION)
- `tag_id → tags.id` (delete CASCADE, update NO ACTION)

## email_templates

EmailTemplate · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `subject` `varchar(255)`, `content` `text`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique email_templates_name_unique (name)`
- Index `unique PRIMARY (id)`

## emails

Email · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `subject` `varchar(255)` nullable, `source` `varchar(255)`, `user_type` `varchar(255)`, `name` `varchar(255)` nullable, `reply` `text` nullable, `is_read` `tinyint(1)`, `folders` `json` nullable, `from` `json` nullable, `sender` `json` nullable, `reply_to` `json` nullable, `cc` `json` nullable, `bcc` `json` nullable, `unique_id` `varchar(255)` nullable, `message_id` `varchar(255)`, `reference_ids` `json` nullable, `person_id` `int unsigned` nullable, `lead_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `parent_id` `int unsigned` nullable

- Index `emails_lead_id_foreign (lead_id)`
- Index `unique emails_message_id_unique (message_id)`
- Index `emails_parent_id_foreign (parent_id)`
- Index `emails_person_id_foreign (person_id)`
- Index `unique emails_unique_id_unique (unique_id)`
- Index `unique PRIMARY (id)`
- `lead_id → leads.id` (delete SET NULL, update NO ACTION)
- `parent_id → emails.id` (delete CASCADE, update NO ACTION)
- `person_id → persons.id` (delete SET NULL, update NO ACTION)

## failed_jobs

Laravel · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `uuid` `varchar(255)`, `connection` `text`, `queue` `text`, `payload` `longtext`, `exception` `longtext`, `failed_at` `timestamp` DEFAULT_GENERATED

- Index `unique failed_jobs_uuid_unique (uuid)`
- Index `unique PRIMARY (id)`

## groups

User · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `description` `varchar(255)` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique groups_name_unique (name)`
- Index `unique PRIMARY (id)`

## import_batches

DataTransfer · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `state` `varchar(255)`, `data` `json`, `summary` `json` nullable, `import_id` `int unsigned`

- Index `import_batches_import_id_foreign (import_id)`
- Index `unique PRIMARY (id)`
- `import_id → imports.id` (delete CASCADE, update NO ACTION)

## imports

DataTransfer · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `state` `varchar(255)`, `process_in_queue` `tinyint(1)`, `type` `varchar(255)`, `action` `varchar(255)`, `validation_strategy` `varchar(255)`, `allowed_errors` `int`, `processed_rows_count` `int`, `invalid_rows_count` `int`, `errors_count` `int`, `errors` `json` nullable, `field_separator` `varchar(255)`, `file_path` `varchar(255)`, `error_file_path` `varchar(255)` nullable, `summary` `json` nullable, `started_at` `datetime` nullable, `completed_at` `datetime` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## job_batches

Laravel · InnoDB · utf8mb4_unicode_ci

`id` `varchar(255)`, `name` `varchar(255)`, `total_jobs` `int`, `pending_jobs` `int`, `failed_jobs` `int`, `failed_job_ids` `text`, `options` `mediumtext` nullable, `cancelled_at` `int` nullable, `created_at` `int`, `finished_at` `int` nullable

- Index `unique PRIMARY (id)`

## jobs

Laravel · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `queue` `varchar(255)`, `payload` `longtext`, `attempts` `tinyint unsigned`, `reserved_at` `int unsigned` nullable, `available_at` `int unsigned`, `created_at` `int unsigned`

- Index `jobs_queue_index (queue)`
- Index `unique PRIMARY (id)`

## lead_activities

Lead · InnoDB · utf8mb4_unicode_ci

`activity_id` `int unsigned`, `lead_id` `int unsigned`

- Index `lead_activities_activity_id_foreign (activity_id)`
- Index `lead_activities_lead_id_foreign (lead_id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)
- `lead_id → leads.id` (delete CASCADE, update NO ACTION)

## lead_pipeline_stages

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `code` `varchar(255)` nullable, `name` `varchar(255)` nullable, `probability` `int`, `sort_order` `int`, `lead_pipeline_id` `int unsigned`

- Index `unique lead_pipeline_stages_code_lead_pipeline_id_unique (code, lead_pipeline_id)`
- Index `lead_pipeline_stages_lead_pipeline_id_foreign (lead_pipeline_id)`
- Index `unique lead_pipeline_stages_name_lead_pipeline_id_unique (name, lead_pipeline_id)`
- Index `unique PRIMARY (id)`
- `lead_pipeline_id → lead_pipelines.id` (delete CASCADE, update NO ACTION)

## lead_pipelines

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `is_default` `tinyint(1)`, `rotten_days` `int`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique lead_pipelines_name_unique (name)`
- Index `unique PRIMARY (id)`

## lead_products

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `quantity` `int`, `price` `decimal(12,4)` nullable, `amount` `decimal(12,4)` nullable, `lead_id` `int unsigned`, `product_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `lead_products_lead_id_foreign (lead_id)`
- Index `lead_products_product_id_foreign (product_id)`
- Index `unique PRIMARY (id)`
- `lead_id → leads.id` (delete CASCADE, update NO ACTION)
- `product_id → products.id` (delete CASCADE, update NO ACTION)

## lead_quotes

Lead · InnoDB · utf8mb4_unicode_ci

`quote_id` `int unsigned`, `lead_id` `int unsigned`

- Index `lead_quotes_lead_id_foreign (lead_id)`
- Index `lead_quotes_quote_id_foreign (quote_id)`
- `lead_id → leads.id` (delete CASCADE, update NO ACTION)
- `quote_id → quotes.id` (delete CASCADE, update NO ACTION)

## lead_sources

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## lead_stages

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `code` `varchar(255)`, `name` `varchar(255)`, `is_user_defined` `tinyint(1)`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## lead_tags

Lead · InnoDB · utf8mb4_unicode_ci

`tag_id` `int unsigned`, `lead_id` `int unsigned`

- Index `lead_tags_lead_id_foreign (lead_id)`
- Index `lead_tags_tag_id_foreign (tag_id)`
- `lead_id → leads.id` (delete CASCADE, update NO ACTION)
- `tag_id → tags.id` (delete CASCADE, update NO ACTION)

## lead_types

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## leads

Lead · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `title` `varchar(255)`, `description` `text` nullable, `lead_value` `decimal(12,4)` nullable, `status` `tinyint(1)` nullable, `lost_reason` `text` nullable, `closed_at` `datetime` nullable, `user_id` `int unsigned` nullable, `person_id` `int unsigned` nullable, `lead_source_id` `int unsigned` nullable, `lead_type_id` `int unsigned` nullable, `lead_pipeline_id` `int unsigned` nullable, `lead_pipeline_stage_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `expected_close_date` `date` nullable

- Index `leads_lead_pipeline_id_foreign (lead_pipeline_id)`
- Index `leads_lead_pipeline_stage_id_foreign (lead_pipeline_stage_id)`
- Index `leads_lead_source_id_foreign (lead_source_id)`
- Index `leads_lead_type_id_foreign (lead_type_id)`
- Index `leads_person_id_foreign (person_id)`
- Index `leads_user_id_foreign (user_id)`
- Index `unique PRIMARY (id)`
- `lead_pipeline_id → lead_pipelines.id` (delete CASCADE, update NO ACTION)
- `lead_pipeline_stage_id → lead_pipeline_stages.id` (delete SET NULL, update NO ACTION)
- `lead_source_id → lead_sources.id` (delete RESTRICT, update NO ACTION)
- `lead_type_id → lead_types.id` (delete RESTRICT, update NO ACTION)
- `person_id → persons.id` (delete RESTRICT, update NO ACTION)
- `user_id → users.id` (delete SET NULL, update NO ACTION)

## marketing_campaigns

Marketing · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `subject` `varchar(255)`, `status` `tinyint(1)`, `type` `varchar(255)`, `mail_to` `varchar(255)`, `spooling` `varchar(255)` nullable, `marketing_template_id` `int unsigned` nullable, `marketing_event_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `marketing_campaigns_marketing_event_id_foreign (marketing_event_id)`
- Index `marketing_campaigns_marketing_template_id_foreign (marketing_template_id)`
- Index `unique PRIMARY (id)`
- `marketing_event_id → marketing_events.id` (delete SET NULL, update NO ACTION)
- `marketing_template_id → email_templates.id` (delete SET NULL, update NO ACTION)

## marketing_events

Marketing · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `description` `varchar(255)`, `date` `date`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## migrations

Laravel migration ledger · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `migration` `varchar(255)`, `batch` `int`

- Index `unique PRIMARY (id)`

## organizations

Contact · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `address` `json` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `user_id` `int unsigned` nullable

- Index `unique organizations_name_unique (name)`
- Index `organizations_user_id_foreign (user_id)`
- Index `unique PRIMARY (id)`
- `user_id → users.id` (delete SET NULL, update NO ACTION)

## person_activities

Contact · InnoDB · utf8mb4_unicode_ci

`activity_id` `int unsigned`, `person_id` `int unsigned`

- Index `person_activities_activity_id_foreign (activity_id)`
- Index `person_activities_person_id_foreign (person_id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)
- `person_id → persons.id` (delete CASCADE, update NO ACTION)

## person_tags

Contact · InnoDB · utf8mb4_unicode_ci

`tag_id` `int unsigned`, `person_id` `int unsigned`

- Index `person_tags_person_id_foreign (person_id)`
- Index `person_tags_tag_id_foreign (tag_id)`
- `person_id → persons.id` (delete CASCADE, update NO ACTION)
- `tag_id → tags.id` (delete CASCADE, update NO ACTION)

## personal_access_tokens

Laravel · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `tokenable_type` `varchar(255)`, `tokenable_id` `bigint unsigned`, `name` `varchar(255)`, `token` `varchar(64)`, `abilities` `text` nullable, `last_used_at` `timestamp` nullable, `expires_at` `timestamp` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique personal_access_tokens_token_unique (token)`
- Index `personal_access_tokens_tokenable_type_tokenable_id_index (tokenable_type, tokenable_id)`
- Index `unique PRIMARY (id)`

## persons

Contact · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `emails` `json`, `contact_numbers` `json` nullable, `organization_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `job_title` `varchar(255)` nullable, `user_id` `int unsigned` nullable, `unique_id` `varchar(255)` nullable

- Index `persons_organization_id_foreign (organization_id)`
- Index `unique persons_unique_id_unique (unique_id)`
- Index `persons_user_id_foreign (user_id)`
- Index `unique PRIMARY (id)`
- `organization_id → organizations.id` (delete SET NULL, update NO ACTION)
- `user_id → users.id` (delete SET NULL, update NO ACTION)

## product_activities

Product · InnoDB · utf8mb4_unicode_ci

`activity_id` `int unsigned`, `product_id` `int unsigned`

- Index `product_activities_activity_id_foreign (activity_id)`
- Index `product_activities_product_id_foreign (product_id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)
- `product_id → products.id` (delete CASCADE, update NO ACTION)

## product_inventories

Product · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `in_stock` `int`, `allocated` `int`, `product_id` `int unsigned`, `warehouse_id` `int unsigned` nullable, `warehouse_location_id` `int unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `product_inventories_product_id_foreign (product_id)`
- Index `product_inventories_warehouse_id_foreign (warehouse_id)`
- Index `product_inventories_warehouse_location_id_foreign (warehouse_location_id)`
- `product_id → products.id` (delete CASCADE, update NO ACTION)
- `warehouse_id → warehouses.id` (delete CASCADE, update NO ACTION)
- `warehouse_location_id → warehouse_locations.id` (delete CASCADE, update NO ACTION)

## product_tags

Product · InnoDB · utf8mb4_unicode_ci

`tag_id` `int unsigned`, `product_id` `int unsigned`

- Index `product_tags_product_id_foreign (product_id)`
- Index `product_tags_tag_id_foreign (tag_id)`
- `product_id → products.id` (delete CASCADE, update NO ACTION)
- `tag_id → tags.id` (delete CASCADE, update NO ACTION)

## products

Product · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `sku` `varchar(255)`, `name` `varchar(255)` nullable, `description` `varchar(255)` nullable, `quantity` `int`, `price` `decimal(12,4)` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `unique products_sku_unique (sku)`

## quote_items

Quote · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `sku` `varchar(255)` nullable, `name` `varchar(255)` nullable, `quantity` `int` nullable, `price` `decimal(12,4)`, `coupon_code` `varchar(255)` nullable, `discount_percent` `decimal(12,4)` nullable, `discount_amount` `decimal(12,4)` nullable, `tax_percent` `decimal(12,4)` nullable, `tax_amount` `decimal(12,4)` nullable, `total` `decimal(12,4)`, `product_id` `int unsigned`, `quote_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `quote_items_quote_id_foreign (quote_id)`
- `quote_id → quotes.id` (delete CASCADE, update NO ACTION)

## quotes

Quote · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `subject` `varchar(255)`, `description` `varchar(255)` nullable, `billing_address` `json` nullable, `shipping_address` `json` nullable, `discount_percent` `decimal(12,4)` nullable, `discount_amount` `decimal(12,4)` nullable, `tax_amount` `decimal(12,4)` nullable, `adjustment_amount` `decimal(12,4)` nullable, `sub_total` `decimal(12,4)` nullable, `grand_total` `decimal(12,4)` nullable, `expired_at` `datetime` nullable, `person_id` `int unsigned`, `user_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `quotes_person_id_foreign (person_id)`
- Index `quotes_user_id_foreign (user_id)`
- `person_id → persons.id` (delete CASCADE, update NO ACTION)
- `user_id → users.id` (delete CASCADE, update NO ACTION)

## reports

Report · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `name` `varchar(255)`, `entity_type` `varchar(255)`, `entity_id` `json` nullable, `user_id` `bigint unsigned` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## roles

User · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `description` `varchar(255)` nullable, `permission_type` `varchar(255)`, `permissions` `json` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## tags

Tag · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `color` `varchar(255)` nullable, `user_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `tags_user_id_foreign (user_id)`
- `user_id → users.id` (delete CASCADE, update NO ACTION)

## user_groups

User · InnoDB · utf8mb4_unicode_ci

`group_id` `int unsigned`, `user_id` `int unsigned`

- Index `user_groups_group_id_foreign (group_id)`
- Index `user_groups_user_id_foreign (user_id)`
- `group_id → groups.id` (delete CASCADE, update NO ACTION)
- `user_id → users.id` (delete CASCADE, update NO ACTION)

## user_password_resets

User · InnoDB · utf8mb4_unicode_ci

`email` `varchar(255)`, `token` `varchar(255)`, `created_at` `timestamp` nullable

- Index `user_password_resets_email_index (email)`

## users

User · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `email` `varchar(255)`, `password` `varchar(255)` nullable, `status` `tinyint(1)`, `view_permission` `varchar(255)` nullable, `role_id` `int unsigned`, `remember_token` `varchar(100)` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable, `image` `varchar(255)` nullable

- Index `unique PRIMARY (id)`
- Index `unique users_email_unique (email)`
- Index `users_role_id_foreign (role_id)`
- `role_id → roles.id` (delete CASCADE, update NO ACTION)

## warehouse_activities

Warehouse · InnoDB · utf8mb4_unicode_ci

`activity_id` `int unsigned`, `warehouse_id` `int unsigned`

- Index `warehouse_activities_activity_id_foreign (activity_id)`
- Index `warehouse_activities_warehouse_id_foreign (warehouse_id)`
- `activity_id → activities.id` (delete CASCADE, update NO ACTION)
- `warehouse_id → warehouses.id` (delete CASCADE, update NO ACTION)

## warehouse_locations

Warehouse · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `warehouse_id` `int unsigned`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `unique warehouse_locations_warehouse_id_name_unique (warehouse_id, name)`
- `warehouse_id → warehouses.id` (delete CASCADE, update NO ACTION)

## warehouse_tags

Warehouse · InnoDB · utf8mb4_unicode_ci

`tag_id` `int unsigned`, `warehouse_id` `int unsigned`

- Index `warehouse_tags_tag_id_foreign (tag_id)`
- Index `warehouse_tags_warehouse_id_foreign (warehouse_id)`
- `tag_id → tags.id` (delete CASCADE, update NO ACTION)
- `warehouse_id → warehouses.id` (delete CASCADE, update NO ACTION)

## warehouses

Warehouse · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `description` `text` nullable, `contact_name` `varchar(255)`, `contact_emails` `json`, `contact_numbers` `json`, `contact_address` `json`, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## web_form_attributes

WebForm · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)` nullable, `placeholder` `varchar(255)` nullable, `is_required` `tinyint(1)`, `is_hidden` `tinyint(1)`, `sort_order` `int` nullable, `attribute_id` `int unsigned`, `web_form_id` `int unsigned`

- Index `unique PRIMARY (id)`
- Index `web_form_attributes_attribute_id_foreign (attribute_id)`
- Index `web_form_attributes_web_form_id_foreign (web_form_id)`
- `attribute_id → attributes.id` (delete CASCADE, update NO ACTION)
- `web_form_id → web_forms.id` (delete CASCADE, update NO ACTION)

## web_forms

WebForm · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `form_id` `varchar(255)`, `title` `varchar(255)`, `description` `text` nullable, `submit_button_label` `text`, `submit_success_action` `varchar(255)`, `submit_success_content` `varchar(255)`, `create_lead` `tinyint(1)`, `background_color` `varchar(255)` nullable, `form_background_color` `varchar(255)` nullable, `form_title_color` `varchar(255)` nullable, `form_submit_button_color` `varchar(255)` nullable, `attribute_label_color` `varchar(255)` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
- Index `unique web_forms_form_id_unique (form_id)`

## webhooks

Automation · InnoDB · utf8mb4_unicode_ci

`id` `bigint unsigned` auto_increment, `name` `varchar(255)`, `entity_type` `varchar(255)`, `description` `varchar(255)` nullable, `method` `varchar(255)`, `end_point` `varchar(255)`, `query_params` `json` nullable, `headers` `json` nullable, `payload_type` `varchar(255)`, `raw_payload_type` `varchar(255)`, `payload` `json` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`

## workflows

Automation · InnoDB · utf8mb4_unicode_ci

`id` `int unsigned` auto_increment, `name` `varchar(255)`, `description` `varchar(255)` nullable, `entity_type` `varchar(255)`, `event` `varchar(255)`, `condition_type` `varchar(255)`, `conditions` `json` nullable, `actions` `json` nullable, `created_at` `timestamp` nullable, `updated_at` `timestamp` nullable

- Index `unique PRIMARY (id)`
