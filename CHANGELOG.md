# `microsoft365wp` Terraform Provider Changelog

## 0.22.0 (2026-12-23)

### security

- The release binaries on GitHub and in the public registries are built with Go 1.27.5 instead of 1.27.4 and `golang.org/x/net` v0.64.0, which fixes GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 (mostly excessive CPU or memory usage in `net/http`, `mime/multipart` and `encoding/json`)

### added

- [device_configuration_assignment](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration_assignment): New resource and data sources for a single assignment of a device configuration. It leaves all other assignments of the policy alone, e.g. for policies that are managed outside of this provider. Do not use it for policies managed with `microsoft365wp_device_configuration` or `microsoft365wp_device_configuration_custom`, as these always write the complete list of assignments. Thanks to mmarcinkevic for GitHub PR #29 / issue #30

### fixed

- [conditional_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/conditional_access_policy): Every plan showed a difference for `exclude_agent_id_service_principals` in `client_applications` if no agent identities were excluded, as MS Graph omits the empty collection. A missing collection is now read as empty, also for `include_agent_id_service_principals` (GH #42)
- [device_management_configuration_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_management_configuration_policy): Assignments are now removed before a policy is deleted. MS Graph could otherwise keep the assignments of deleted policies with ADMX-backed settings internally, and assignment filters used in them could no longer be deleted (error 400, "An assignment filter is associated with existing assignments")

### changed

- Update MS Graph metadata & docs

### breaking

- [cloud_pc_device_image](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/cloud_pc_device_image): The data source no longer has the attribute `status_details`, as Microsoft has removed the deprecated property from MS Graph. Use `error_code` instead


## 0.21.8 (2026-11-27)

### changed

- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Plans of resources with OData derived types need about 3 to 4 times less CPU time, especially [device_management_configuration_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_management_configuration_policy) with many settings (e.g. a plan of 157 settings catalog policies took 37 s instead of 110 s). The framework derived the type of nested attributes from their whole subtree for every value while planning, and the provider now caches these types


## 0.21.7 (2026-11-27)

### added

- [browser_site_list](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/browser_site_list): New resource and data sources for the Microsoft Edge Internet Explorer mode site lists (Enterprise Mode Site List), with their sites and shared cookies as nested sets. There is no draft stage, as every create and update writes the sites and shared cookies and then publishes the list, so the published list equals the configuration afterwards. Changes left pending elsewhere (e.g. saved but not published in the Microsoft 365 admin center) show up as drift and are overwritten. Writes are serialized, as MS Graph silently loses parallel writes to a list. Sites must be unique by `web_url` and shared cookies by `display_name`, `host_or_domain`, `path` and `host_only` (case-insensitive), and a domain cookie (`host_only = false`) needs a leading dot in `host_or_domain`; all of this is checked at plan time
- [device_enrollment_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_enrollment_configuration): The Windows enrollment status page (`windows10_esp`) supports `install_quality_updates` and `allow_non_blocking_app_installation` (both default `false`), also with no selected apps (MS Graph rejects `allow_non_blocking_app_installation = true` together with an empty app list in one request, so the provider writes the list separately). Thanks to mmarcinkevic for GitHub PR #32 / issue #33

### fixed

- All resources: An unchanged configuration could plan configured values of set elements back to the provider default, e.g. a `mobile_app` assignment with `intent = "uninstall"` next to one without `intent` planned `"uninstall" -> "required"`, or a `cloud_pc_provisioning_policy` domain join configuration `"hybridAzureADJoin" -> "azureADJoin"`. The planned elements of every nested set are now ordered like the configuration before defaults are applied; no configuration change is needed. Assignment filters (`filter_type`) were not affected in practice
- [authentication_strength_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_strength_policy): A create could fail with "Authentication strength policy display names must be unique." although the policy was not in the state, and every following apply failed the same way. The error now names the existing policy with its `id` and shows the `import` block that takes it over; an import block in the same configuration imports it without a create
- [device_enrollment_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_enrollment_configuration): A create or update no longer shows a warning when the priority does not change (`setPriority` with the current priority returns HTTP 400, it is now skipped)
- GitHub releases: The release binaries no longer report the version `v<x>+dirty` and `vcs.modified=true` in their build info

### changed

- [device_enrollment_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_enrollment_configuration): A Windows enrollment status page on which `install_quality_updates` or `allow_non_blocking_app_installation` has been enabled elsewhere (e.g. in the Intune portal) now plans it back to `false` unless the configuration sets it
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Retries of MS Graph requests after a 5xx, 429 or connection error are logged at log level INFO for all resources, since the retried requests do not show up in the request and response logs
- Update Go dependencies


## 0.21.6 (2026-11-26)

### security

- The release binaries on GitHub and in the public registries are built with Go 1.27.4 instead of 1.26.10, which fixes GO-2026-6859 (CVE-2026-97054) in `net/http` (an HTTP/1 server crash, the provider only uses `net/http` as a client)

### fixed

- [dep_enrollment_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/dep_enrollment_profile), [named_location](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/named_location): A `moved` block from another provider (e.g. from `msgraph_resource` or `azuread_named_location`) failed with OpenTofu for all but the first instance of a resource with several instances (`count` or `for_each`), with "Unable to Move Resource State" and this provider as the source provider address (OpenTofu bug [#4880](https://github.com/opentofu/opentofu/issues/4880))

### changed

- Update MS Graph metadata & docs


## 0.21.5 (2026-11-26)

### added

- [dep_enrollment_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/dep_enrollment_profile): New resource and data sources for classic Apple DEP enrollment profiles (iOS/iPadOS and macOS) of an enrollment program token. Updates always send the complete profile, as MS Graph resets the Setup Assistant settings of a profile (skip flags, `enabled_skip_keys` and `itunes_pairing_mode`) when an update does not contain them. Existing profiles can be moved to this resource with a `moved` block from a `msgraph_resource` with the url `deviceManagement/depOnboardingSettings/<id>/enrollmentProfiles`, or imported with their plain `id`
- [dep_default_enrollment_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/dep_default_enrollment_profile): New resource to make a classic DEP enrollment profile or an ADE enrollment policy the default profile of its enrollment program token, without changing the profile itself


## 0.21.4 (2026-11-25)

### added

- [named_location](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/named_location): Existing named locations can be moved to this resource with a `moved` block from `azuread_named_location` or from a `msgraph_resource` with the url `identity/conditionalAccess/namedLocations`. This keeps the named location (and its `id`) and needs no `import` block with the `id`. Requires Terraform 1.8 or OpenTofu 1.10 or later


## 0.21.3 (2026-11-25)

### added

- [named_location](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/named_location): New resource and data sources for Conditional Access named locations (`ip`, `country`, `compliant_network`, `service_tag` and `private_link`). Trusted named locations are untrusted before they get deleted (MS Graph refuses to delete them otherwise), and an existing compliant network named location is used instead of creating a new one. Named locations used by Conditional Access policies should have `lifecycle { create_before_destroy = true }`. The docs show how to migrate from `azuread_named_location` without recreating the named locations
- [unified_rbac_resource_action](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_rbac_resource_action): New resource and data sources for Entra protected actions, i.e. to require a Conditional Access authentication context for a resource action of the `microsoft.directory` namespace (e.g. creating Conditional Access policies or named locations)
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): The logged access token claims include `xms_cc`, `xms_ssm` and `acrs`, and claims challenges and the claims of the tokens requested for them are logged at log level INFO

### fixed

- [conditional_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/conditional_access_policy): Reading or deleting a policy right after creating it no longer leaves duplicate or orphaned policies behind (MS Graph returns 404 or 403 for new policies for a while and might not delete them). Reads are retried, and deletes are retried and verified, deleting the policy again if needed
- [conditional_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/conditional_access_policy): Creating or updating a policy that uses a named location created a few seconds earlier no longer fails with error 400 (code 1040), the write is retried for up to 30 seconds
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Retries for eventual consistency in MS Graph (e.g. of `directory_setting` and `cross_tenant_access_policy_configuration_default`) stopped after about 15 seconds, regardless of how long they were meant to run


## 0.21.2 (2026-11-24)

### security

- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Logged MS Graph requests no longer contain the access token (the `Authorization` header is redacted). Request and response dumps are now logged at log level DEBUG instead of INFO

### added

- [device_and_app_management_role_assignment](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_and_app_management_role_assignment), [device_and_app_management_role_definition](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_and_app_management_role_definition), [role_scope_tag](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/role_scope_tag): New resources and data sources for Intune role-based access control (role definitions, role assignments and scope tags)
- [conditional_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/conditional_access_policy): `sign_in_risk_levels`, `user_risk_levels` and `service_principal_risk_levels` accept the new value `notEvaluated` (note that MS Graph currently still rejects it with error 400, code 1007, as the service lags behind its metadata)
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Add `enable_claims_challenge` (or environment variable `ARM_ENABLE_CLAIMS_CHALLENGE`). If `true`, the provider answers MS Graph claims challenges, so objects protected by Entra protected actions (e.g. Conditional Access policies that require an authentication context) can be managed with app-only authentication. Supported with client secret, client certificate and OIDC authentication

### fixed

- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): OData references (`@odata.id` and `@odata.bind`) now use the configured MS Graph endpoint instead of `graph.microsoft.com`, which fixes them in national clouds (e.g. `environment = "usgovernment"`) (GH #21)


## 0.21.1 (2026-11-18)

### security

- Update Go dependencies, including `golang.org/x/crypto` v0.59.0 (GO-2026-5932; not reachable from provider code according to `govulncheck`)

### added

- [directory_setting](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/directory_setting): Add `destroy_resets_managed_values_only`. If `true`, destroying the resource resets only the values listed in `values` to the defaults of the template and keeps the setting, instead of deleting the setting with all of its values (including those maintained outside of Terraform)
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): The docs of all resources have an Import section with the format of the import id (singletons don't need to be imported) (GH #41)

### fixed

- [authorization_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authorization_policy): Fix differences on every plan for `allow_user_consent_for_risky_apps` in tenants where MS Graph returns `null` for it (now read as `false`, the default) (GH #40)


## 0.21.0 (2026-11-17)

### added

- [directory_setting](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/directory_setting): New resource and data sources for tenant-wide directory settings (e.g. `Group.Unified` or `Password Rule Settings`). `values` is a map, and only the configured names are managed. Existing settings can be imported by their template id, so the same import block works in every tenant (GH #37)
- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default), [cross_tenant_access_policy_configuration_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_partner): Add `inbound_trust.is_compliant_network_accepted` (keeps the value from MS Graph if not configured)

### fixed

- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default), [cross_tenant_access_policy_configuration_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_partner): Updates of `inbound_trust` no longer reset the compliant network trust setting of the tenant (MS Graph replaces the whole object)
- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default): Fix updates failing with 404 shortly after a preceding write, and differences in a plan right after an apply (the provider now waits until MS Graph returns the written values)
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Fix concurrent requests to MS Graph interfering with each other's retry handling (e.g. a request losing its retry on 404)

### breaking

- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default): `block_service_provider_outbound_access` is read-only now, as MS Graph rejected setting it to `true` for every identity tried. Remove it from configurations


## 0.20.5 (2026-11-15)

### security

- Update `golang.org/x/net` to v0.62.0 (GO-2026-6866, GO-2026-6860; not reachable from provider code according to `govulncheck`)

### added

- [device_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration): Add `postpone_reboot_until_after_deadline_for_feature_updates`, `postpone_reboot_until_after_deadline_for_quality_updates`, `deadline_grace_period_for_feature_updates_in_days` and `deadline_grace_period_for_quality_updates_in_days` to `windows_update_for_business`
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Support creating and updating `macos_lob` (macOS line-of-business app) with a `.pkg` upload, e.g. for the Intune Company Portal that Platform SSO registration during Automated Device Enrollment requires. Changing `bundle_id` forces replacement (GH #39)

### fixed

- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Fix outdated values of `publishing_state`, `upload_state`, `committed_content_version` and `size` in the state after creating an app with a file upload or uploading a new file (they were only corrected by the next refresh)

### changed

- Update MS Graph metadata & docs


## 0.20.4 (2026-11-13)

### fixed

- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Fix updates failing with "Target Geography is invalid" (e.g. for region group `ireland`) and differences on every plan for `microsoft_managed_desktop.profile` and `user_settings_persistence_configuration` (GH #27)
- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Fix differences on every plan if only one of `region_group` and `region_name` is configured, if `provisioning_type` is not configured or if `local_admin_enabled` is configured
- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default): Fix updates failing with 403 "Invalid properties in the request body" by sending `block_service_provider_outbound_access` separately and only if it changes (GH #38)
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Fix `windows_office_suite` configured with `office_configuration_xml` (designer settings are not sent to MS Graph anymore, which led to differences on every plan and to failing updates or replacements) (GH #26)
- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Fix "Provider returned invalid result object after apply" if several values inside the same element of a set are only known after apply

### changed

- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Changing `provisioning_type` forces replacement now (MS Graph silently ignores changes), `local_admin_enabled` is deprecated as MS Graph ignores it (use `local_admin_enabled` of `cloud_pc_user_setting` instead)
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Setting or removing `windows_office_suite.office_configuration_xml` forces replacement now (MS Graph does not allow to switch between XML and designer configuration)


## 0.20.3 (2026-11-11)

### added

- [group_assigned_licenses](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/group_assigned_licenses): New resource that manages the licenses directly assigned to a group as one unit. Every change is written with a single `assignLicense` call, which avoids the lost assignments of `group_assigned_license` when several licenses of one group change in the same run. Creating it applies the configured licenses on top of existing ones (no import needed); `authoritative = true` also removes all other licenses of the group
- [profile_card_property](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/profile_card_property): New resource and data sources for the profile card properties of the organization
- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Add `telecom_provider_settings` to the SMS and voice method configurations

### changed

- [group_assigned_license](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/group_assigned_license): Document that changes to several licenses of the same group in one run may get lost and point to `group_assigned_licenses`
- Update MS Graph metadata & docs


## 0.20.2 (2026-10-23)

### added

- [authorization_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authorization_policy): Add `default_user_role_permissions.allowed_to_create_agent_identity_blueprints` (_Users can register agent identity blueprints_). Microsoft enables this setting for all users on 2026-11-04 unless it is disabled beforehand; the provider default `true` matches MS Graph
- [identity_governance_workflow](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_governance_workflow): Add scope `selected_agent_builder_platforms` (currently rejected by MS Graph for workflows)
- [unified_role_definition](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_definition): Add read-only `deleted_date_time`
- [unified_role_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_management_policy): Add rule type `custom_extension`

### fixed

- Docs: Fix examples for `identity_governance_workflow` (outdated attribute names) and `unified_role_management_policy` (sort rules from the data source by id to avoid a diff on every rule)

### changed

- Update MS Graph metadata & docs


## 0.20.1 (2026-10-20)

### fixed

- [cross_tenant_access_policy_configuration_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_partner): Make `block_service_provider_outbound_access` read-only as MS Graph rejects it for partners (every update failed with `Invalid properties in the request body` since 0.20.0) (GH #34)
- [cross_tenant_access_policy_configuration_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_partner): Keep MS Graph value of `automatic_user_consent_settings` if not configured (fixes perpetual diff and failing update with HTTP 400) (GH #35)
- [device_registration_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_registration_policy): Make `azure_ad_join.is_admin_configurable` and `azure_ad_registration.is_admin_configurable` read-only as MS Graph ignores them on write (configured values other than the ones from MS Graph showed up as a diff on every plan). **Remove these attributes from your configuration.** (GH #19)
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Default `publisher` to an empty string as Intune requires it (e.g. `winget` apps did not get installed otherwise) (GH #16)


## 0.20.0 (2026-10-12)

### added

- [mobile_threat_defense_connector_microsoft_defender](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_threat_defense_connector_microsoft_defender): New singleton resource and data source for the settings of the Microsoft Defender for Endpoint connector in Intune
- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Add `snapshot_reset_mode` (value from MS Graph is kept if not configured)
- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default): Add `app_service_connect_inbound`, `block_service_provider_outbound_access`, `m365_collaboration_inbound` and `m365_collaboration_outbound` (values from MS Graph are kept if not configured)
- [identity_governance_workflow](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_governance_workflow): Add read-only `quarantine_details`

### fixed

- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Fix `Invalid Object Attribute Type` error on plan if `include_targets` attributes are not configured (default values had been mixed up between attributes of different types since 0.18.4)

### changed

- Update dependencies
- Update MS Graph metadata & docs (adds new attributes to several resources, e.g. agent conditions for `conditional_access_policy`)


## 0.19.0 (2026-09-25)

### added

- [device_configuration.windows10_device_firmware_configuration_interface](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration#nestedatt--windows10_device_firmware_configuration_interface): Add Device Firmware Configuration Interface (DFCI) (GH #18)

### fixed

- [Provider](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/): Use Microsoft Graph endpoint of configured `environment` / `metadata_host` (GH #21)
- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Ignore undocumented `Password` method configuration (GH #28)
- [synchronization_schema_json](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/synchronization_schema_json): Ignore array order in JSON semantic equality


## 0.18.4 (2026-07-30)

### fixed

- [unified_role_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_management_policy): Improve performance

## 0.18.3 (2026-07-24)

### fixed (1 change)

- Crash when planning Intune OMA-URI policies with read-only permissions

## 0.18.2 (2026-06-26)

### changed (3 changes)

- Update dependencies
- Update MS Graph metadata & docs
- Update hashicorp/go-azure-sdk & provider schema


## 0.18.1 (2026-05-22)

### fixed

- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): URL-encode base64 block ID in upload URL

### changed

- Update dependencies


## 0.18.0 (2026-02-16)

### added

- [connector](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/connector)
- [connector_group](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/connector_group)
- [connector_group_application](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/connector_group_application)
- [connector_group_member_connector](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/connector_group_member_connector)
- [networkaccess_tenant_status](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/networkaccess_tenant_status)
- Implement TF plugin framework default values

### fixed

- [group_assigned_license](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/group_assigned_license): Fix concurrency issues

### changed

- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Fix examples
- [mobile_app.android_managed_store](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app#nestedatt--android_managed_store): Update docs
- [windows_management_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/windows_management_app): Update docs
- Update MS Graph metadata & docs
- Update MS Graph metadata & docs (again)
- Update dependencies
- Enhance/cleanup [docs](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/)
- Changelog: Reformat, add links to docs
- msgraphutils.SingletonSyntheticIdGraphToTerraformMiddleware

### breaking

- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Add verifiable_credentials
- [authorization_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authorization_policy): Align default values
- [authorization_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authorization_policy): Align default values (again)
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app): Align default values


## 0.17.4 (2025-12-03)

### changed

- [conditional_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/conditional_access_policy): Update


## 0.17.3 (2025-12-02)

### added

- [administrative_unit](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/administrative_unit)

### changed

- Update dependencies


## 0.17.2 (2025-11-20)

### fixed

- [unified_role_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_management_policy): Fix unknown value after create

### changed

- Update dependencies


## 0.17.1 (2025-10-21)

### fixed

- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Ignore VerifiableCredentials
- [unified_role_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_management_policy): Fix invisible state drift

### changed

- Update dependencies


## 0.17.0 (2025-07-08)

### added

- [application](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/application) (data sources only)
- [attribute_set](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/attribute_set)
- [cross_tenant_identity_sync_policy_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_identity_sync_policy_partner)
- [custom_security_attribute_definition](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/custom_security_attribute_definition)
- [device_compliance_script](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_compliance_script)
- [external_identities_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/external_identities_policy)
- [group](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/group) (data sources only)
- [group_assigned_license](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/group_assigned_license)
- [intune_branding_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/intune_branding_profile)
- [service_principal](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/service_principal) (data sources only)
- [subscribed_sku](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/subscribed_sku) (data sources only)
- [user](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/user) (data sources only)

### fixed

- assignmentTarget: Fix filter_id
- [azure_ad_windows_autopilot_deployment_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/azure_ad_windows_autopilot_deployment_profile): Fix locale="" on create

### changed

- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Convert null from MS Graph to "migrationComplete"
- Update dependencies
- Update MS Graph metadata & docs

### breaking

- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Add qr_code_pin


## 0.16.0 (2025-03-12)

### added

- [authentication_combination_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_combination_configuration)
- [authentication_flows_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_flows_policy)
- [authorization_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authorization_policy)
- [cloud_pc_device_image](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/cloud_pc_device_image) (data sources only)
- [cloud_pc_gallery_image](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/cloud_pc_gallery_image) (data sources only)
- [connected_organization](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/connected_organization)
- [cross_tenant_access_policy_configuration_default](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_default)
- [cross_tenant_access_policy_configuration_partner](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy_configuration_partner)
- [cross_tenant_access_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cross_tenant_access_policy)
- [device_configuration.windows10_general](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration#nestedatt--windows10_general)
- [device_management_script](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_management_script)
- [device_registration_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_registration_policy)
- [identity_governance_custom_task_extension](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_governance_custom_task_extension)
- [identity_governance_lifecycle_management_settings](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_governance_lifecycle_management_settings)
- [identity_governance_task_definition](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/identity_governance_task_definition) (data sources only)
- [identity_governance_workflow](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_governance_workflow)
- [identity_governance_workflow_version](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/identity_governance_workflow_version) (data sources only)
- [identity_security_defaults_enforcement_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/identity_security_defaults_enforcement_policy)
- [mobility_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobility_management_policy)
- [sharepoint_settings](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/sharepoint_settings)
- [synchronization_schema_json](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/synchronization_schema_json)
- [unified_role_definition](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_definition)
- [unified_role_management_policy_assignment](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/data-sources/unified_role_management_policy_assignment) (data sources only)
- [unified_role_management_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/unified_role_management_policy)
- [windows_management_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/windows_management_app)

### changed

- Allow import of non-importable resources
- Update dependencies
- Update MS Graph metadata & docs
- Enhance data source filters
- Singular data sources: Support entity selection by attribute filters
- Singular data sources: Support entity selection by OData filter
- Update dependencies
- Update MS Graph metadata & docs

### breaking

- [android_managed_app_protection](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/android_managed_app_protection): Fix/update provider defaults
- [authentication_methods_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_methods_policy): Fix/update provider defaults
- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Add image_display_name
- [device_management_configuration_policy_json](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_management_configuration_policy_json): Adapt to match device_management_configuration_policy
- [ios_managed_app_protection](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/ios_managed_app_protection): Fix/update provider defaults


## 0.15.1 (2024-12-11)

### fixed

- Fix authentication_methods_policy

### changed

- Update dependencies


## 0.15.0 (2024-12-10)

### added

- [authentication_context_class_reference](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/authentication_context_class_reference)
- [device_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration): Add edition_upgrade
- [mobile_app](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/mobile_app)
- Add provider function parse_intunewin_metadata
- Add provider function parse_appxmsix_metadata
- [windows_driver_update_profile](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/windows_driver_update_profile)

### fixed

- [cloud_pc_provisioning_policy](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/cloud_pc_provisioning_policy): Fix region_name handling
- Fix handling of read-only attributes in nested derived types

### changed

- Docs: Major overhaul and various enhancements
- Update metadata: No relevant changes
- cloud_pc_*: Adapt for current MS Graph behavior

### breaking

- Cleanup handling of various base64 encoded attributes


## 0.14.0 (2024-10-30)

### changed

- Update MS Graph metadata
- Update dependencies


## 0.13.0 (2024-09-11)

### added

- [device_configuration](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration): Support android_work_profile_general_device
- [device_configuration.ios_device_features](https://registry.terraform.io/providers/terraprovider/microsoft365wp/latest/docs/resources/device_configuration#nestedatt--ios_device_features): Support ios_single_sign_on_extension

### fixed

- Avoid state corruption when deleting

### changed

- Convert warning to info if entity has vanished from graph
- Docs: Include description and allow values for enum types
- Update graph metadata
