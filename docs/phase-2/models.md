# Models and repositories

Static inventory under packages/Webkul. Table names use explicit overrides or Eloquent plural snake case. Relationship methods show the declared relationship type. Repository targets come from model() or an imported contract. Proxy files are omitted. Verify dynamic bindings and inherited methods before implementation.

## Activity

- Model Activity → `activities` · user (belongsTo), participants (hasMany), files (hasMany), leads (belongsToMany), persons (belongsToMany), products (belongsToMany), warehouses (belongsToMany)
- Model File → `activity_files` · activity (belongsTo)
- Model Participant → `activity_participants` · activity (belongsTo), user (belongsTo), person (belongsTo)
- ActivityRepository → `'Webkul\Activity\Contracts\Activity'` · create, update, getActivities, isDurationOverlapping
- FileRepository → `File::class`
- ParticipantRepository → `'Webkul\Activity\Contracts\Participant'`

## Attribute

- Model Attribute → `attributes` · options (hasMany)
- Model AttributeOption → `attribute_options` · attribute (belongsTo)
- Model AttributeValue → `attribute_values` · attribute (belongsTo), entity (morphTo)
- AttributeOptionRepository → `'Webkul\Attribute\Contracts\AttributeOption'`
- AttributeRepository → `'Webkul\Attribute\Contracts\Attribute'` · create, update, getAttributeByCode, getLookUpOptions, getLookUpEntity
- AttributeValueRepository → `AttributeValue::class` · save, isValueUnique, sanitizeEmailAndPhone, getAttributeLabel

## Automation

- Model Webhook → `webhooks`
- Model Workflow → `workflows`
- WebhookRepository → `Webhook::class`
- WorkflowRepository → `Workflow::class`

## Contact

- Model Organization → `organizations` · persons (hasMany), user (belongsTo)
- Model Person → `persons` · user (belongsTo), organization (belongsTo), activities (belongsToMany), tags (belongsToMany), leads (hasMany)
- OrganizationRepository → `Organization::class` · create, update, delete
- PersonRepository → `Person::class` · create, update, getCustomerCount, fetchOrCreateOrganizationByName

## Core

- Model CoreConfig → `core_config`
- Model Country → `countries`
- Model CountryState → `country_states`
- CoreConfigRepository → `CoreConfig::class` · search, create, recursiveArray, countDim
- CountryRepository → `'Webkul\Core\Contracts\Country'`
- CountryStateRepository → `'Webkul\Core\Contracts\CountryState'`

## DataGrid

- Model SavedFilter → `datagrid_saved_filters`
- SavedFilterRepository → `SavedFilter::class`

## DataTransfer

- Model Import → `imports` · batches (hasMany)
- Model ImportBatch → `import_batches` · import (belongsTo)
- ImportBatchRepository → `ImportBatch::class`
- ImportRepository → `Import::class`

## Email

- Model Attachment → `email_attachments` · email (belongsTo)
- Model Email → `emails` · parent (belongsTo), lead (belongsTo), emails (hasMany), person (belongsTo), tags (belongsToMany), attachments (hasMany)
- AttachmentRepository → `Attachment::class` · uploadAttachments
- EmailRepository → `Email::class` · create, update, sanitizeEmails

## EmailTemplate

- Model EmailTemplate → `email_templates`
- EmailTemplateRepository → `'Webkul\EmailTemplate\Contracts\EmailTemplate'`

## Lead

- Model Lead → `leads` · user (belongsTo), person (belongsTo), type (belongsTo), source (belongsTo), pipeline (belongsTo), stage (belongsTo), activities (belongsToMany), products (hasMany), emails (hasMany), quotes (belongsToMany), tags (belongsToMany)
- Model Pipeline → `lead_pipelines` · leads (hasMany), stages (hasMany)
- Model Product → `lead_products` · product (belongsTo), lead (belongsTo)
- Model Source → `lead_sources` · leads (hasMany)
- Model Stage → `lead_pipeline_stages` · pipeline (belongsTo), leads (hasMany)
- Model Type → `lead_types` · leads (hasMany)
- LeadRepository → `Lead::class` · getLeadsQuery, create, update
- PipelineRepository → `'Webkul\Lead\Contracts\Pipeline'` · create, update, getDefaultPipeline
- ProductRepository → `'Webkul\Lead\Contracts\Product'`
- SourceRepository → `'Webkul\Lead\Contracts\Source'`
- StageRepository → `'Webkul\Lead\Contracts\Stage'`
- TypeRepository → `'Webkul\Lead\Contracts\Type'`

## Marketing

- Model Campaign → `marketing_campaigns` · email_template (belongsTo), event (belongsTo)
- Model Event → `marketing_events` · campaigns (hasMany)
- CampaignRepository → `Campaign::class`
- EventRepository → `Event::class`

## Product

- Model Product → `products` · warehouses (belongsToMany), locations (belongsToMany), inventories (hasMany), tags (belongsToMany), activities (belongsToMany)
- Model ProductInventory → `product_inventories` · product (belongsTo), warehouse (belongsTo), location (belongsTo)
- ProductInventoryRepository → `'Webkul\Product\Contracts\ProductInventory'`
- ProductRepository → `Product::class` · create, update, saveInventories, getProductCount, getInventoriesGroupedByWarehouse

## Quote

- Model Quote → `quotes` · items (hasMany), user (belongsTo), person (belongsTo), leads (belongsToMany)
- Model QuoteItem → `quote_items` · quote (belongsTo)
- QuoteItemRepository → `'Webkul\Quote\Contracts\QuoteItem'` · create, update
- QuoteRepository → `Quote::class` · create, update, getQuotesCount

## Report

- Model Report → `reports`
- ReportRepository → `Report::class` · create, findWhere

## Tag

- Model Tag → `tags` · user (belongsTo)
- TagRepository → `'Webkul\Tag\Contracts\Tag'`

## User

- Model Group → `groups` · users (belongsToMany)
- Model Role → `roles` · users (hasMany)
- Model User → `users` · role (belongsTo), groups (belongsToMany)
- GroupRepository → `'Webkul\User\Contracts\Group'`
- RoleRepository → `'Webkul\User\Contracts\Role'`
- UserRepository → `'Webkul\User\Contracts\User'` · getCurrentUserGroupsUserIds

## Warehouse

- Model Location → `warehouse_locations` · warehouse (belongsTo)
- Model Warehouse → `warehouses` · locations (hasMany), tags (belongsToMany), activities (belongsToMany)
- LocationRepository → `'Webkul\Warehouse\Contracts\Location'`
- WarehouseRepository → `Warehouse::class` · create, update

## WebForm

- Model WebForm → `web_forms` · attributes (hasMany)
- Model WebFormAttribute → `web_form_attributes` · attribute (belongsTo), web_form (belongsTo)
- WebFormAttributeRepository → `'Webkul\WebForm\Contracts\WebFormAttribute'`
- WebFormRepository → `WebForm::class` · create, update
