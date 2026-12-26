# Route and ACL inventory

246 routes, 227 with the user alias, 147 of those with a matching Admin or WebForm ACL route entry. 115 ACL entries.

Reconstructed with the Laravel router from the Admin and Front groups, WebForm and Installer files, and routes/api.php. Prefixes use admin and api. Excludes vendor and framework routes, global middleware and controller-level checks. Blank ACL cells require review and do not establish public access. GET includes implicit HEAD.

ACL names without a route match are listed here. admin.quotes.mail, admin.activities.create, admin.contacts.users.index, admin.settings.groups.create, admin.settings.users.create, admin.settings.warehouse.index, admin.settings.warehouse.create, admin.settings.warehouse.store, admin.settings.warehouse.edit, admin.settings.warehouse.update, admin.settings.warehouse.delete, admin.settings.marketing.events.create, admin.settings.marketing.campaigns.create, admin.settings.data_transfer.imports.imports, admin.settings.tags.create

| Method | URI | Name | Controller action | Declared middleware after exclusions | ACL keys |
|---|---|---|---|---|---|
| GET,HEAD | `/admin` |  | `Admin\Controller@redirectToLogin` | web, admin_locale |  |
| GET,HEAD | `/admin/login` | admin.session.create | `Admin\User\SessionController@create` | web, admin_locale |  |
| POST | `/admin/login` | admin.session.store | `Admin\User\SessionController@store` | web, admin_locale |  |
| DELETE | `/admin/logout` | admin.session.destroy | `Admin\User\SessionController@destroy` | web, admin_locale |  |
| GET,HEAD | `/admin/forget-password` | admin.forgot_password.create | `Admin\User\ForgotPasswordController@create` | web, admin_locale |  |
| POST | `/admin/forget-password` | admin.forgot_password.store | `Admin\User\ForgotPasswordController@store` | web, admin_locale |  |
| GET,HEAD | `/admin/reset-password/{token}` | admin.reset_password.create | `Admin\User\ResetPasswordController@create` | web, admin_locale |  |
| POST | `/admin/reset-password` | admin.reset_password.store | `Admin\User\ResetPasswordController@store` | web, admin_locale |  |
| GET,HEAD | `/admin/leads` | admin.leads.index | `Admin\Lead\LeadController@index` | web, admin_locale, user | leads |
| GET,HEAD | `/admin/leads/create` | admin.leads.create | `Admin\Lead\LeadController@create` | web, admin_locale, user | leads.create |
| POST | `/admin/leads/create` | admin.leads.store | `Admin\Lead\LeadController@store` | web, admin_locale, user | leads.create |
| POST | `/admin/leads/create-by-ai` | admin.leads.create_by_ai | `Admin\Lead\LeadController@createByAI` | web, admin_locale, user |  |
| GET,HEAD | `/admin/leads/view/{id}` | admin.leads.view | `Admin\Lead\LeadController@view` | web, admin_locale, user | leads.view |
| GET,HEAD | `/admin/leads/edit/{id}` | admin.leads.edit | `Admin\Lead\LeadController@edit` | web, admin_locale, user | leads.edit |
| PUT | `/admin/leads/edit/{id}` | admin.leads.update | `Admin\Lead\LeadController@update` | web, admin_locale, user | leads.edit |
| PUT | `/admin/leads/attributes/edit/{id}` | admin.leads.attributes.update | `Admin\Lead\LeadController@updateAttributes` | web, admin_locale, user |  |
| PUT | `/admin/leads/stage/edit/{id}` | admin.leads.stage.update | `Admin\Lead\LeadController@updateStage` | web, admin_locale, user |  |
| GET,HEAD | `/admin/leads/search` | admin.leads.search | `Admin\Lead\LeadController@search` | web, admin_locale, user |  |
| DELETE | `/admin/leads/{id}` | admin.leads.delete | `Admin\Lead\LeadController@destroy` | web, admin_locale, user | leads.delete |
| POST | `/admin/leads/mass-update` | admin.leads.mass_update | `Admin\Lead\LeadController@massUpdate` | web, admin_locale, user | leads.edit |
| POST | `/admin/leads/mass-destroy` | admin.leads.mass_delete | `Admin\Lead\LeadController@massDestroy` | web, admin_locale, user | leads.delete |
| GET,HEAD | `/admin/leads/get/{pipeline_id?}` | admin.leads.get | `Admin\Lead\LeadController@get` | web, admin_locale, user |  |
| DELETE | `/admin/leads/product/{lead_id}` | admin.leads.product.remove | `Admin\Lead\LeadController@removeProduct` | web, admin_locale, user |  |
| PUT | `/admin/leads/product/{lead_id}` | admin.leads.product.add | `Admin\Lead\LeadController@addProduct` | web, admin_locale, user |  |
| GET,HEAD | `/admin/leads/kanban/look-up` | admin.leads.kanban.look_up | `Admin\Lead\LeadController@kanbanLookup` | web, admin_locale, user |  |
| GET,HEAD | `/admin/leads/{id}/activities` | admin.leads.activities.index | `Admin\Lead\ActivityController@index` | web, admin_locale, user |  |
| POST | `/admin/leads/{id}/tags` | admin.leads.tags.attach | `Admin\Lead\TagController@attach` | web, admin_locale, user | settings.other_settings.tags.create |
| DELETE | `/admin/leads/{id}/tags` | admin.leads.tags.detach | `Admin\Lead\TagController@detach` | web, admin_locale, user | settings.other_settings.tags.delete |
| POST | `/admin/leads/{id}/emails` | admin.leads.emails.store | `Admin\Lead\EmailController@store` | web, admin_locale, user |  |
| DELETE | `/admin/leads/{id}/emails` | admin.leads.emails.detach | `Admin\Lead\EmailController@detach` | web, admin_locale, user |  |
| POST | `/admin/leads/quotes/{quote_id}/mail` | admin.leads.quotes.mail | `Admin\Lead\QuoteController@mail` | web, admin_locale, user | quotes.mail |
| DELETE | `/admin/leads/quotes/{quote_id?}` | admin.leads.quotes.delete | `Admin\Lead\QuoteController@delete` | web, admin_locale, user |  |
| POST | `/admin/mail/create` | admin.mail.store | `Admin\Mail\EmailController@store` | web, admin_locale, user, sanitize_url | mail.compose |
| PUT | `/admin/mail/edit/{id}` | admin.mail.update | `Admin\Mail\EmailController@update` | web, admin_locale, user, sanitize_url | mail.edit |
| GET,HEAD | `/admin/mail/attachment-download/{id?}` | admin.mail.attachment_download | `Admin\Mail\EmailController@download` | web, admin_locale, user, sanitize_url |  |
| GET,HEAD | `/admin/mail/{route?}` | admin.mail.index | `Admin\Mail\EmailController@index` | web, admin_locale, user, sanitize_url | mail, mail.inbox, mail.draft, mail.outbox, mail.sent, mail.trash |
| GET,HEAD | `/admin/mail/{route}/{id}` | admin.mail.view | `Admin\Mail\EmailController@view` | web, admin_locale, user, sanitize_url | mail.view |
| DELETE | `/admin/mail/{id}` | admin.mail.delete | `Admin\Mail\EmailController@destroy` | web, admin_locale, user, sanitize_url | mail.delete |
| POST | `/admin/mail/mass-update` | admin.mail.mass_update | `Admin\Mail\EmailController@massUpdate` | web, admin_locale, user, sanitize_url |  |
| POST | `/admin/mail/mass-destroy` | admin.mail.mass_delete | `Admin\Mail\EmailController@massDestroy` | web, admin_locale, user, sanitize_url | mail.delete |
| POST | `/admin/mail/inbound-parse` | admin.mail.inbound_parse | `Admin\Mail\EmailController@inboundParse` | web, admin_locale, sanitize_url |  |
| POST | `/admin/mail/{id}/tags` | admin.mail.tags.attach | `Admin\Mail\TagController@attach` | web, admin_locale, user, sanitize_url |  |
| DELETE | `/admin/mail/{id}/tags` | admin.mail.tags.detach | `Admin\Mail\TagController@detach` | web, admin_locale, user, sanitize_url |  |
| GET,HEAD | `/admin/settings/settings` | admin.settings.index | `Admin\Settings\SettingController@index` | web, admin_locale, user | settings |
| GET,HEAD | `/admin/settings/settings/search` | admin.settings.search | `Admin\Settings\SettingController@search` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/groups` | admin.settings.groups.index | `Admin\Settings\GroupController@index` | web, admin_locale, user | settings.user, settings.user.groups |
| POST | `/admin/settings/groups/create` | admin.settings.groups.store | `Admin\Settings\GroupController@store` | web, admin_locale, user | settings.user.groups.create |
| GET,HEAD | `/admin/settings/groups/edit/{id}` | admin.settings.groups.edit | `Admin\Settings\GroupController@edit` | web, admin_locale, user | settings.user.groups.edit |
| PUT | `/admin/settings/groups/edit/{id}` | admin.settings.groups.update | `Admin\Settings\GroupController@update` | web, admin_locale, user | settings.user.groups.edit |
| DELETE | `/admin/settings/groups/{id}` | admin.settings.groups.delete | `Admin\Settings\GroupController@destroy` | web, admin_locale, user | settings.user.groups.delete |
| GET,HEAD | `/admin/settings/types` | admin.settings.types.index | `Admin\Settings\TypeController@index` | web, admin_locale, user | settings.lead, settings.lead.types |
| POST | `/admin/settings/types/create` | admin.settings.types.store | `Admin\Settings\TypeController@store` | web, admin_locale, user | settings.lead.types.create |
| GET,HEAD | `/admin/settings/types/edit/{id?}` | admin.settings.types.edit | `Admin\Settings\TypeController@edit` | web, admin_locale, user | settings.lead.types.edit |
| PUT | `/admin/settings/types/edit/{id}` | admin.settings.types.update | `Admin\Settings\TypeController@update` | web, admin_locale, user | settings.lead.types.edit |
| DELETE | `/admin/settings/types/{id}` | admin.settings.types.delete | `Admin\Settings\TypeController@destroy` | web, admin_locale, user | settings.lead.types.delete |
| GET,HEAD | `/admin/settings/roles` | admin.settings.roles.index | `Admin\Settings\RoleController@index` | web, admin_locale, user | settings.user, settings.user.roles |
| GET,HEAD | `/admin/settings/roles/create` | admin.settings.roles.create | `Admin\Settings\RoleController@create` | web, admin_locale, user | settings.user.roles.create |
| POST | `/admin/settings/roles/create` | admin.settings.roles.store | `Admin\Settings\RoleController@store` | web, admin_locale, user | settings.user.roles.create |
| GET,HEAD | `/admin/settings/roles/edit/{id}` | admin.settings.roles.edit | `Admin\Settings\RoleController@edit` | web, admin_locale, user | settings.user.roles.edit |
| PUT | `/admin/settings/roles/edit/{id}` | admin.settings.roles.update | `Admin\Settings\RoleController@update` | web, admin_locale, user | settings.user.roles.edit |
| DELETE | `/admin/settings/roles/{id}` | admin.settings.roles.delete | `Admin\Settings\RoleController@destroy` | web, admin_locale, user | settings.user.roles.delete |
| GET,HEAD | `/admin/settings/web-forms` | admin.settings.web_forms.index | `Admin\Settings\WebFormController@index` | web, admin_locale, user, user | settings.other_settings.web_forms |
| GET,HEAD | `/admin/settings/web-forms/create` | admin.settings.web_forms.create | `Admin\Settings\WebFormController@create` | web, admin_locale, user, user | settings.other_settings.web_forms.create |
| POST | `/admin/settings/web-forms/create` | admin.settings.web_forms.store | `Admin\Settings\WebFormController@store` | web, admin_locale, user, user | settings.other_settings.web_forms.create |
| GET,HEAD | `/admin/settings/web-forms/edit/{id?}` | admin.settings.web_forms.edit | `Admin\Settings\WebFormController@edit` | web, admin_locale, user, user | settings.other_settings.web_forms.edit |
| PUT | `/admin/settings/web-forms/edit/{id}` | admin.settings.web_forms.update | `Admin\Settings\WebFormController@update` | web, admin_locale, user, user | settings.other_settings.web_forms.edit |
| DELETE | `/admin/settings/web-forms/{id}` | admin.settings.web_forms.delete | `Admin\Settings\WebFormController@destroy` | web, admin_locale, user, user | settings.other_settings.web_forms.delete |
| GET,HEAD | `/admin/settings/workflows` | admin.settings.workflows.index | `Admin\Settings\WorkflowController@index` | web, admin_locale, user | settings.automation, settings.automation.workflows |
| GET,HEAD | `/admin/settings/workflows/create` | admin.settings.workflows.create | `Admin\Settings\WorkflowController@create` | web, admin_locale, user | settings.automation.workflows.create |
| POST | `/admin/settings/workflows/create` | admin.settings.workflows.store | `Admin\Settings\WorkflowController@store` | web, admin_locale, user | settings.automation.workflows.create |
| GET,HEAD | `/admin/settings/workflows/edit/{id?}` | admin.settings.workflows.edit | `Admin\Settings\WorkflowController@edit` | web, admin_locale, user | settings.automation.workflows.edit |
| PUT | `/admin/settings/workflows/edit/{id}` | admin.settings.workflows.update | `Admin\Settings\WorkflowController@update` | web, admin_locale, user | settings.automation.workflows.edit |
| DELETE | `/admin/settings/workflows/{id}` | admin.settings.workflows.delete | `Admin\Settings\WorkflowController@destroy` | web, admin_locale, user | settings.automation.workflows.delete |
| GET,HEAD | `/admin/settings/webhooks` | admin.settings.webhooks.index | `Admin\Settings\WebhookController@index` | web, admin_locale, user | settings.automation.webhooks |
| GET,HEAD | `/admin/settings/webhooks/create` | admin.settings.webhooks.create | `Admin\Settings\WebhookController@create` | web, admin_locale, user | settings.automation.webhooks.create |
| POST | `/admin/settings/webhooks/create` | admin.settings.webhooks.store | `Admin\Settings\WebhookController@store` | web, admin_locale, user | settings.automation.webhooks.create |
| GET,HEAD | `/admin/settings/webhooks/edit/{id?}` | admin.settings.webhooks.edit | `Admin\Settings\WebhookController@edit` | web, admin_locale, user | settings.automation.webhooks.edit |
| PUT | `/admin/settings/webhooks/edit/{id}` | admin.settings.webhooks.update | `Admin\Settings\WebhookController@update` | web, admin_locale, user | settings.automation.webhooks.edit |
| DELETE | `/admin/settings/webhooks/{id}` | admin.settings.webhooks.delete | `Admin\Settings\WebhookController@destroy` | web, admin_locale, user | settings.automation.webhooks.delete |
| GET,HEAD | `/admin/settings/tags` | admin.settings.tags.index | `Admin\Settings\TagController@index` | web, admin_locale, user | settings.other_settings, settings.other_settings.tags |
| POST | `/admin/settings/tags/create` | admin.settings.tags.store | `Admin\Settings\TagController@store` | web, admin_locale, user | settings.other_settings.tags.create |
| GET,HEAD | `/admin/settings/tags/edit/{id}` | admin.settings.tags.edit | `Admin\Settings\TagController@edit` | web, admin_locale, user | settings.other_settings.tags.edit |
| PUT | `/admin/settings/tags/edit/{id}` | admin.settings.tags.update | `Admin\Settings\TagController@update` | web, admin_locale, user | settings.other_settings.tags.edit |
| GET,HEAD | `/admin/settings/tags/search` | admin.settings.tags.search | `Admin\Settings\TagController@search` | web, admin_locale, user |  |
| DELETE | `/admin/settings/tags/{id}` | admin.settings.tags.delete | `Admin\Settings\TagController@destroy` | web, admin_locale, user | settings.other_settings.tags.delete |
| POST | `/admin/settings/tags/mass-destroy` | admin.settings.tags.mass_delete | `Admin\Settings\TagController@massDestroy` | web, admin_locale, user | settings.other_settings.tags.delete |
| GET,HEAD | `/admin/settings/users` | admin.settings.users.index | `Admin\Settings\UserController@index` | web, admin_locale, user | settings.user, settings.user.users |
| POST | `/admin/settings/users/create` | admin.settings.users.store | `Admin\Settings\UserController@store` | web, admin_locale, user | settings.user.users.create |
| GET,HEAD | `/admin/settings/users/edit/{id?}` | admin.settings.users.edit | `Admin\Settings\UserController@edit` | web, admin_locale, user | settings.user.users.edit |
| PUT | `/admin/settings/users/edit/{id}` | admin.settings.users.update | `Admin\Settings\UserController@update` | web, admin_locale, user | settings.user.users.edit |
| GET,HEAD | `/admin/settings/users/search` | admin.settings.users.search | `Admin\Settings\UserController@search` | web, admin_locale, user |  |
| DELETE | `/admin/settings/users/{id}` | admin.settings.users.delete | `Admin\Settings\UserController@destroy` | web, admin_locale, user | settings.user.users.delete |
| POST | `/admin/settings/users/mass-update` | admin.settings.users.mass_update | `Admin\Settings\UserController@massUpdate` | web, admin_locale, user | settings.user.users.edit |
| POST | `/admin/settings/users/mass-destroy` | admin.settings.users.mass_delete | `Admin\Settings\UserController@massDestroy` | web, admin_locale, user | settings.user.users.delete |
| GET,HEAD | `/admin/settings/pipelines` | admin.settings.pipelines.index | `Admin\Settings\PipelineController@index` | web, admin_locale, user | settings.lead, settings.lead.pipelines |
| GET,HEAD | `/admin/settings/pipelines/create` | admin.settings.pipelines.create | `Admin\Settings\PipelineController@create` | web, admin_locale, user | settings.lead.pipelines.create |
| POST | `/admin/settings/pipelines/create` | admin.settings.pipelines.store | `Admin\Settings\PipelineController@store` | web, admin_locale, user | settings.lead.pipelines.create |
| GET,HEAD | `/admin/settings/pipelines/edit/{id?}` | admin.settings.pipelines.edit | `Admin\Settings\PipelineController@edit` | web, admin_locale, user | settings.lead.pipelines.edit |
| POST | `/admin/settings/pipelines/edit/{id}` | admin.settings.pipelines.update | `Admin\Settings\PipelineController@update` | web, admin_locale, user | settings.lead.pipelines.edit |
| DELETE | `/admin/settings/pipelines/{id}` | admin.settings.pipelines.delete | `Admin\Settings\PipelineController@destroy` | web, admin_locale, user | settings.lead.pipelines.delete |
| GET,HEAD | `/admin/settings/sources` | admin.settings.sources.index | `Admin\Settings\SourceController@index` | web, admin_locale, user | settings.lead, settings.lead.sources |
| POST | `/admin/settings/sources/create` | admin.settings.sources.store | `Admin\Settings\SourceController@store` | web, admin_locale, user | settings.lead.sources.create |
| GET,HEAD | `/admin/settings/sources/edit/{id?}` | admin.settings.sources.edit | `Admin\Settings\SourceController@edit` | web, admin_locale, user | settings.lead.sources.edit |
| PUT | `/admin/settings/sources/edit/{id}` | admin.settings.sources.update | `Admin\Settings\SourceController@update` | web, admin_locale, user | settings.lead.sources.edit |
| DELETE | `/admin/settings/sources/{id}` | admin.settings.sources.delete | `Admin\Settings\SourceController@destroy` | web, admin_locale, user | settings.lead.sources.delete |
| GET,HEAD | `/admin/settings/attributes` | admin.settings.attributes.index | `Admin\Settings\AttributeController@index` | web, admin_locale, user | settings.automation, settings.automation.attributes |
| GET,HEAD | `/admin/settings/attributes/check-unique-validation` | admin.settings.attributes.check_unique_validation | `Admin\Settings\AttributeController@checkUniqueValidation` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/attributes/create` | admin.settings.attributes.create | `Admin\Settings\AttributeController@create` | web, admin_locale, user | settings.automation.attributes.create |
| POST | `/admin/settings/attributes/create` | admin.settings.attributes.store | `Admin\Settings\AttributeController@store` | web, admin_locale, user | settings.automation.attributes.create |
| GET,HEAD | `/admin/settings/attributes/edit/{id}` | admin.settings.attributes.edit | `Admin\Settings\AttributeController@edit` | web, admin_locale, user | settings.automation.attributes.edit |
| PUT | `/admin/settings/attributes/edit/{id}` | admin.settings.attributes.update | `Admin\Settings\AttributeController@update` | web, admin_locale, user | settings.automation.attributes.edit |
| GET,HEAD | `/admin/settings/attributes/lookup/{lookup?}` | admin.settings.attributes.lookup | `Admin\Settings\AttributeController@lookup` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/attributes/lookup-entity/{lookup?}` | admin.settings.attributes.lookup_entity | `Admin\Settings\AttributeController@lookupEntity` | web, admin_locale, user |  |
| DELETE | `/admin/settings/attributes/{id}` | admin.settings.attributes.delete | `Admin\Settings\AttributeController@destroy` | web, admin_locale, user | settings.automation.attributes.delete |
| GET,HEAD | `/admin/settings/attributes/{id}/options` | admin.settings.attributes.options | `Admin\Settings\AttributeController@getAttributeOptions` | web, admin_locale, user |  |
| POST | `/admin/settings/attributes/mass-update` | admin.settings.attributes.mass_update | `Admin\Settings\AttributeController@massUpdate` | web, admin_locale, user | settings.automation.attributes.edit |
| POST | `/admin/settings/attributes/mass-destroy` | admin.settings.attributes.mass_delete | `Admin\Settings\AttributeController@massDestroy` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/attributes/download` | admin.settings.attributes.download | `Admin\Settings\AttributeController@download` | web, admin_locale, user |  |
| PUT | `/admin/settings/warehouses/edit/{id}` | admin.settings.warehouses.update | `Admin\Settings\Warehouse\WarehouseController@update` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses` | admin.settings.warehouses.index | `Admin\Settings\Warehouse\WarehouseController@index` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/search` | admin.settings.warehouses.search | `Admin\Settings\Warehouse\WarehouseController@search` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/{id}/products` | admin.settings.warehouses.products.index | `Admin\Settings\Warehouse\WarehouseController@products` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/create` | admin.settings.warehouses.create | `Admin\Settings\Warehouse\WarehouseController@create` | web, admin_locale, user |  |
| POST | `/admin/settings/warehouses/create` | admin.settings.warehouses.store | `Admin\Settings\Warehouse\WarehouseController@store` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/view/{id}` | admin.settings.warehouses.view | `Admin\Settings\Warehouse\WarehouseController@view` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/edit/{id?}` | admin.settings.warehouses.edit | `Admin\Settings\Warehouse\WarehouseController@edit` | web, admin_locale, user |  |
| DELETE | `/admin/settings/warehouses/{id}` | admin.settings.warehouses.delete | `Admin\Settings\Warehouse\WarehouseController@destroy` | web, admin_locale, user |  |
| POST | `/admin/settings/warehouses/{id}/tags` | admin.settings.warehouses.tags.attach | `Admin\Settings\Warehouse\TagController@attach` | web, admin_locale, user |  |
| DELETE | `/admin/settings/warehouses/{id}/tags` | admin.settings.warehouses.tags.detach | `Admin\Settings\Warehouse\TagController@detach` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/warehouses/{id}/activities` | admin.settings.warehouse.activities.index | `Admin\Settings\Warehouse\ActivityController@index` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/locations/search` | admin.settings.locations.search | `Admin\Settings\LocationController@search` | web, admin_locale, user |  |
| POST | `/admin/settings/locations/create` | admin.settings.locations.store | `Admin\Settings\LocationController@store` | web, admin_locale, user |  |
| PUT | `/admin/settings/locations/edit/{id}` | admin.settings.locations.update | `Admin\Settings\LocationController@update` | web, admin_locale, user |  |
| DELETE | `/admin/settings/locations/{id}` | admin.settings.locations.delete | `Admin\Settings\LocationController@destroy` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/email-templates` | admin.settings.email_templates.index | `Admin\Settings\EmailTemplateController@index` | web, admin_locale, user | settings.automation, settings.automation.email_templates |
| GET,HEAD | `/admin/settings/email-templates/create` | admin.settings.email_templates.create | `Admin\Settings\EmailTemplateController@create` | web, admin_locale, user | settings.automation.email_templates.create |
| POST | `/admin/settings/email-templates/create` | admin.settings.email_templates.store | `Admin\Settings\EmailTemplateController@store` | web, admin_locale, user | settings.automation.email_templates.create |
| GET,HEAD | `/admin/settings/email-templates/edit/{id?}` | admin.settings.email_templates.edit | `Admin\Settings\EmailTemplateController@edit` | web, admin_locale, user | settings.automation.email_templates.edit |
| PUT | `/admin/settings/email-templates/edit/{id}` | admin.settings.email_templates.update | `Admin\Settings\EmailTemplateController@update` | web, admin_locale, user | settings.automation.email_templates.edit |
| DELETE | `/admin/settings/email-templates/{id}` | admin.settings.email_templates.delete | `Admin\Settings\EmailTemplateController@destroy` | web, admin_locale, user | settings.automation.email_templates.delete |
| GET,HEAD | `/admin/settings/marketing/events` | admin.settings.marketing.events.index | `Admin\Settings\Marketing\EventController@index` | web, admin_locale, user | settings.automation.events |
| POST | `/admin/settings/marketing/events/create` | admin.settings.marketing.events.store | `Admin\Settings\Marketing\EventController@store` | web, admin_locale, user | settings.automation.events.create |
| GET,HEAD | `/admin/settings/marketing/events/edit/{id?}` | admin.settings.marketing.events.edit | `Admin\Settings\Marketing\EventController@edit` | web, admin_locale, user | settings.automation.events.edit |
| PUT | `/admin/settings/marketing/events/edit/{id}` | admin.settings.marketing.events.update | `Admin\Settings\Marketing\EventController@update` | web, admin_locale, user | settings.automation.events.edit |
| DELETE | `/admin/settings/marketing/events/{id}` | admin.settings.marketing.events.delete | `Admin\Settings\Marketing\EventController@destroy` | web, admin_locale, user | settings.automation.events.delete |
| POST | `/admin/settings/marketing/events/mass-destroy` | admin.settings.marketing.events.mass_delete | `Admin\Settings\Marketing\EventController@massDestroy` | web, admin_locale, user | settings.automation.events.delete |
| GET,HEAD | `/admin/settings/marketing/campaigns` | admin.settings.marketing.campaigns.index | `Admin\Settings\Marketing\CampaignsController@index` | web, admin_locale, user | settings.automation.campaigns |
| GET,HEAD | `/admin/settings/marketing/campaigns/events` | admin.settings.marketing.campaigns.events | `Admin\Settings\Marketing\CampaignsController@getEvents` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/marketing/campaigns/email-templates` | admin.settings.marketing.campaigns.email-templates | `Admin\Settings\Marketing\CampaignsController@getEmailTemplates` | web, admin_locale, user |  |
| POST | `/admin/settings/marketing/campaigns` | admin.settings.marketing.campaigns.store | `Admin\Settings\Marketing\CampaignsController@store` | web, admin_locale, user | settings.automation.campaigns.create |
| GET,HEAD | `/admin/settings/marketing/campaigns/{id}` | admin.settings.marketing.campaigns.edit | `Admin\Settings\Marketing\CampaignsController@show` | web, admin_locale, user | settings.automation.campaigns.edit |
| PUT | `/admin/settings/marketing/campaigns/{id}` | admin.settings.marketing.campaigns.update | `Admin\Settings\Marketing\CampaignsController@update` | web, admin_locale, user | settings.automation.campaigns.edit |
| DELETE | `/admin/settings/marketing/campaigns/{id}` | admin.settings.marketing.campaigns.delete | `Admin\Settings\Marketing\CampaignsController@destroy` | web, admin_locale, user | settings.automation.campaigns.delete |
| POST | `/admin/settings/marketing/campaigns/mass-destroy` | admin.settings.marketing.campaigns.mass_delete | `Admin\Settings\Marketing\CampaignsController@massDestroy` | web, admin_locale, user | settings.automation.campaigns.delete |
| GET,HEAD | `/admin/settings/data-transfer/imports` | admin.settings.data_transfer.imports.index | `Admin\Settings\DataTransfer\ImportController@index` | web, admin_locale, user | settings.automation.data_transfer, settings.automation.data_transfer.imports |
| GET,HEAD | `/admin/settings/data-transfer/imports/create` | admin.settings.data_transfer.imports.create | `Admin\Settings\DataTransfer\ImportController@create` | web, admin_locale, user | settings.automation.data_transfer.imports.create |
| POST | `/admin/settings/data-transfer/imports/create` | admin.settings.data_transfer.imports.store | `Admin\Settings\DataTransfer\ImportController@store` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/edit/{id}` | admin.settings.data_transfer.imports.edit | `Admin\Settings\DataTransfer\ImportController@edit` | web, admin_locale, user | settings.automation.data_transfer.imports.edit |
| PUT | `/admin/settings/data-transfer/imports/update/{id}` | admin.settings.data_transfer.imports.update | `Admin\Settings\DataTransfer\ImportController@update` | web, admin_locale, user |  |
| DELETE | `/admin/settings/data-transfer/imports/destroy/{id}` | admin.settings.data_transfer.imports.delete | `Admin\Settings\DataTransfer\ImportController@destroy` | web, admin_locale, user | settings.automation.data_transfer.imports.delete |
| GET,HEAD | `/admin/settings/data-transfer/imports/import/{id}` | admin.settings.data_transfer.imports.import | `Admin\Settings\DataTransfer\ImportController@import` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/validate/{id}` | admin.settings.data_transfer.imports.validate | `Admin\Settings\DataTransfer\ImportController@validateImport` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/start/{id}` | admin.settings.data_transfer.imports.start | `Admin\Settings\DataTransfer\ImportController@start` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/link/{id}` | admin.settings.data_transfer.imports.link | `Admin\Settings\DataTransfer\ImportController@link` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/index/{id}` | admin.settings.data_transfer.imports.index_data | `Admin\Settings\DataTransfer\ImportController@indexData` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/stats/{id}/{state?}` | admin.settings.data_transfer.imports.stats | `Admin\Settings\DataTransfer\ImportController@stats` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/download-sample/{sample?}` | admin.settings.data_transfer.imports.download_sample | `Admin\Settings\DataTransfer\ImportController@downloadSample` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/download/{id}` | admin.settings.data_transfer.imports.download | `Admin\Settings\DataTransfer\ImportController@download` | web, admin_locale, user |  |
| GET,HEAD | `/admin/settings/data-transfer/imports/download-error-report/{id}` | admin.settings.data_transfer.imports.download_error_report | `Admin\Settings\DataTransfer\ImportController@downloadErrorReport` | web, admin_locale, user |  |
| GET,HEAD | `/admin/products` | admin.products.index | `Admin\Products\ProductController@index` | web, admin_locale, user, user | products |
| GET,HEAD | `/admin/products/create` | admin.products.create | `Admin\Products\ProductController@create` | web, admin_locale, user, user | products.create |
| POST | `/admin/products/create` | admin.products.store | `Admin\Products\ProductController@store` | web, admin_locale, user, user | products.create |
| GET,HEAD | `/admin/products/view/{id}` | admin.products.view | `Admin\Products\ProductController@view` | web, admin_locale, user, user | products.view |
| GET,HEAD | `/admin/products/edit/{id}` | admin.products.edit | `Admin\Products\ProductController@edit` | web, admin_locale, user, user | products.edit |
| PUT | `/admin/products/edit/{id}` | admin.products.update | `Admin\Products\ProductController@update` | web, admin_locale, user, user | products.edit |
| GET,HEAD | `/admin/products/search` | admin.products.search | `Admin\Products\ProductController@search` | web, admin_locale, user, user |  |
| GET,HEAD | `/admin/products/{id}/warehouses` | admin.products.warehouses | `Admin\Products\ProductController@warehouses` | web, admin_locale, user, user |  |
| POST | `/admin/products/{id}/inventories/{warehouseId?}` | admin.products.inventories.store | `Admin\Products\ProductController@storeInventories` | web, admin_locale, user, user |  |
| DELETE | `/admin/products/{id}` | admin.products.delete | `Admin\Products\ProductController@destroy` | web, admin_locale, user, user | products.delete |
| POST | `/admin/products/mass-destroy` | admin.products.mass_delete | `Admin\Products\ProductController@massDestroy` | web, admin_locale, user, user | products.delete |
| GET,HEAD | `/admin/products/{id}/activities` | admin.products.activities.index | `Admin\Products\ActivityController@index` | web, admin_locale, user, user |  |
| POST | `/admin/products/{id}/tags` | admin.products.tags.attach | `Admin\Products\TagController@attach` | web, admin_locale, user, user |  |
| DELETE | `/admin/products/{id}/tags` | admin.products.tags.detach | `Admin\Products\TagController@detach` | web, admin_locale, user, user |  |
| GET,HEAD | `/admin/contacts/persons` | admin.contacts.persons.index | `Admin\Contact\Persons\PersonController@index` | web, admin_locale, user | contacts.persons |
| GET,HEAD | `/admin/contacts/persons/create` | admin.contacts.persons.create | `Admin\Contact\Persons\PersonController@create` | web, admin_locale, user | contacts.persons.create |
| POST | `/admin/contacts/persons/create` | admin.contacts.persons.store | `Admin\Contact\Persons\PersonController@store` | web, admin_locale, user | contacts.persons.create |
| GET,HEAD | `/admin/contacts/persons/view/{id}` | admin.contacts.persons.view | `Admin\Contact\Persons\PersonController@show` | web, admin_locale, user | contacts.persons.view |
| GET,HEAD | `/admin/contacts/persons/edit/{id}` | admin.contacts.persons.edit | `Admin\Contact\Persons\PersonController@edit` | web, admin_locale, user | contacts.persons.edit |
| PUT | `/admin/contacts/persons/edit/{id}` | admin.contacts.persons.update | `Admin\Contact\Persons\PersonController@update` | web, admin_locale, user | contacts.persons.edit |
| GET,HEAD | `/admin/contacts/persons/search` | admin.contacts.persons.search | `Admin\Contact\Persons\PersonController@search` | web, admin_locale, user |  |
| DELETE | `/admin/contacts/persons/{id}` | admin.contacts.persons.delete | `Admin\Contact\Persons\PersonController@destroy` | web, admin_locale, user, throttle:100,60 | contacts.persons.delete |
| POST | `/admin/contacts/persons/mass-destroy` | admin.contacts.persons.mass_delete | `Admin\Contact\Persons\PersonController@massDestroy` | web, admin_locale, user | contacts.persons.delete |
| POST | `/admin/contacts/persons/{id}/tags` | admin.contacts.persons.tags.attach | `Admin\Contact\Persons\TagController@attach` | web, admin_locale, user |  |
| DELETE | `/admin/contacts/persons/{id}/tags` | admin.contacts.persons.tags.detach | `Admin\Contact\Persons\TagController@detach` | web, admin_locale, user |  |
| GET,HEAD | `/admin/contacts/persons/{id}/activities` | admin.contacts.persons.activities.index | `Admin\Contact\Persons\ActivityController@index` | web, admin_locale, user |  |
| GET,HEAD | `/admin/contacts/organizations` | admin.contacts.organizations.index | `Admin\Contact\OrganizationController@index` | web, admin_locale, user | contacts.organizations |
| GET,HEAD | `/admin/contacts/organizations/create` | admin.contacts.organizations.create | `Admin\Contact\OrganizationController@create` | web, admin_locale, user | contacts.organizations.create |
| POST | `/admin/contacts/organizations/create` | admin.contacts.organizations.store | `Admin\Contact\OrganizationController@store` | web, admin_locale, user | contacts.organizations.create |
| GET,HEAD | `/admin/contacts/organizations/edit/{id?}` | admin.contacts.organizations.edit | `Admin\Contact\OrganizationController@edit` | web, admin_locale, user | contacts.organizations.edit |
| PUT | `/admin/contacts/organizations/edit/{id}` | admin.contacts.organizations.update | `Admin\Contact\OrganizationController@update` | web, admin_locale, user | contacts.organizations.edit |
| DELETE | `/admin/contacts/organizations/{id}` | admin.contacts.organizations.delete | `Admin\Contact\OrganizationController@destroy` | web, admin_locale, user | contacts.organizations.delete |
| PUT | `/admin/contacts/organizations/mass-destroy` | admin.contacts.organizations.mass_delete | `Admin\Contact\OrganizationController@massDestroy` | web, admin_locale, user | contacts.organizations.delete |
| GET,HEAD | `/admin/activities` | admin.activities.index | `Admin\Activity\ActivityController@index` | web, admin_locale, user | activities |
| GET,HEAD | `/admin/activities/get` | admin.activities.get | `Admin\Activity\ActivityController@get` | web, admin_locale, user |  |
| POST | `/admin/activities/create` | admin.activities.store | `Admin\Activity\ActivityController@store` | web, admin_locale, user | activities.create |
| GET,HEAD | `/admin/activities/edit/{id}` | admin.activities.edit | `Admin\Activity\ActivityController@edit` | web, admin_locale, user | activities.edit |
| PUT | `/admin/activities/edit/{id}` | admin.activities.update | `Admin\Activity\ActivityController@update` | web, admin_locale, user | activities.edit |
| GET,HEAD | `/admin/activities/download/{id}` | admin.activities.file_download | `Admin\Activity\ActivityController@download` | web, admin_locale, user |  |
| DELETE | `/admin/activities/{id}` | admin.activities.delete | `Admin\Activity\ActivityController@destroy` | web, admin_locale, user | activities.delete |
| POST | `/admin/activities/mass-update` | admin.activities.mass_update | `Admin\Activity\ActivityController@massUpdate` | web, admin_locale, user | activities.edit |
| POST | `/admin/activities/mass-destroy` | admin.activities.mass_delete | `Admin\Activity\ActivityController@massDestroy` | web, admin_locale, user | activities.delete |
| GET,HEAD | `/admin/quotes` | admin.quotes.index | `Admin\Quote\QuoteController@index` | web, admin_locale, user | quotes |
| GET,HEAD | `/admin/quotes/create/{lead_id?}` | admin.quotes.create | `Admin\Quote\QuoteController@create` | web, admin_locale, user | quotes.create |
| POST | `/admin/quotes/create` | admin.quotes.store | `Admin\Quote\QuoteController@store` | web, admin_locale, user | quotes.create |
| GET,HEAD | `/admin/quotes/edit/{id?}` | admin.quotes.edit | `Admin\Quote\QuoteController@edit` | web, admin_locale, user | quotes.edit |
| PUT | `/admin/quotes/edit/{id}` | admin.quotes.update | `Admin\Quote\QuoteController@update` | web, admin_locale, user | quotes.edit |
| GET,HEAD | `/admin/quotes/print/{id?}` | admin.quotes.print | `Admin\Quote\QuoteController@print` | web, admin_locale, user | quotes.print |
| DELETE | `/admin/quotes/{id}` | admin.quotes.delete | `Admin\Quote\QuoteController@destroy` | web, admin_locale, user | quotes.delete |
| GET,HEAD | `/admin/quotes/search` | admin.quotes.search | `Admin\Quote\QuoteController@search` | web, admin_locale, user |  |
| GET,HEAD | `/admin/quotes/lead-products/{lead_id}` | admin.quotes.lead_products | `Admin\Quote\QuoteController@leadProducts` | web, admin_locale, user |  |
| POST | `/admin/quotes/mass-destroy` | admin.quotes.mass_delete | `Admin\Quote\QuoteController@massDestroy` | web, admin_locale, user | quotes.delete |
| GET,HEAD | `/admin/configuration/search` | admin.configuration.search | `Admin\Configuration\ConfigurationController@search` | web, admin_locale, user |  |
| GET,HEAD | `/admin/configuration/{slug?}/{slug2?}` | admin.configuration.index | `Admin\Configuration\ConfigurationController@index` | web, admin_locale, user | configuration |
| POST | `/admin/configuration/{slug?}/{slug2?}` | admin.configuration.store | `Admin\Configuration\ConfigurationController@store` | web, admin_locale, user |  |
| GET,HEAD | `/admin/configuration/{slug?}/{slug2?}/{path}` | admin.configuration.download | `Admin\Configuration\ConfigurationController@download` | web, admin_locale, user |  |
| GET,HEAD | `/admin/dashboard` | admin.dashboard.index | `Admin\DashboardController@index` | web, admin_locale, user | dashboard |
| GET,HEAD | `/admin/dashboard/stats` | admin.dashboard.stats | `Admin\DashboardController@stats` | web, admin_locale, user |  |
| POST | `/admin/datagrid/datagrid/saved-filters` | admin.datagrid.saved_filters.store | `Admin\DataGrid\SavedFilterController@store` | web, admin_locale, user |  |
| GET,HEAD | `/admin/datagrid/datagrid/saved-filters` | admin.datagrid.saved_filters.index | `Admin\DataGrid\SavedFilterController@get` | web, admin_locale, user |  |
| PUT | `/admin/datagrid/datagrid/saved-filters/{id}` | admin.datagrid.saved_filters.update | `Admin\DataGrid\SavedFilterController@update` | web, admin_locale, user |  |
| DELETE | `/admin/datagrid/datagrid/saved-filters/{id}` | admin.datagrid.saved_filters.destroy | `Admin\DataGrid\SavedFilterController@destroy` | web, admin_locale, user |  |
| GET,HEAD | `/admin/datagrid/datagrid/look-up` | admin.datagrid.look_up | `Admin\DataGridController@lookUp` | web, admin_locale, user |  |
| POST | `/admin/tinymce/upload` | admin.tinymce.upload | `Admin\TinyMCEController@upload` | web, admin_locale, user |  |
| GET,HEAD | `/admin/account` | admin.user.account.edit | `Admin\User\AccountController@edit` | web, admin_locale, user |  |
| PUT | `/admin/account/update` | admin.user.account.update | `Admin\User\AccountController@update` | web, admin_locale, user |  |
| GET,HEAD | `/` | krayin.home | `Admin\Controller@redirectToLogin` | web, admin_locale |  |
| GET,HEAD | `/web-forms/forms/{id}/form.js` | admin.settings.web_forms.form_js | `WebForm\WebFormController@formJS` | web, admin_locale |  |
| GET,HEAD | `/web-forms/forms/{id}/form.html` | admin.settings.web_forms.preview | `WebForm\WebFormController@preview` | web, admin_locale |  |
| POST | `/web-forms/forms/{id}` | admin.settings.web_forms.form_store | `WebForm\WebFormController@formStore` | web, admin_locale |  |
| GET,HEAD | `/web-forms/form/{id}/form.html` | admin.settings.web_forms.view | `WebForm\WebFormController@view` | web, admin_locale, user | settings.other_settings.web_forms.view |
| GET,HEAD | `/install` | installer.index | `Installer\InstallerController@index` | web, installer_locale |  |
| POST | `/install/api/env-file-setup` | installer.env_file_setup | `Installer\InstallerController@envFileSetup` | web, installer_locale, Illuminate\Session\Middleware\StartSession |  |
| POST | `/install/api/run-migration` | installer.run_migration | `Installer\InstallerController@runMigration` | installer_locale, Illuminate\Session\Middleware\StartSession |  |
| POST | `/install/api/run-seeder` | installer.run_seeder | `Installer\InstallerController@runSeeder` | installer_locale, Illuminate\Session\Middleware\StartSession |  |
| POST | `/install/api/admin-config-setup` | installer.admin_config_setup | `Installer\InstallerController@adminConfigSetup` | installer_locale, Illuminate\Session\Middleware\StartSession |  |
| GET,HEAD | `/api/user` |  | `Closure` | api, auth:api |  |
