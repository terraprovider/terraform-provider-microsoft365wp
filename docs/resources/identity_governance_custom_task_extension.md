---
page_title: "microsoft365wp_identity_governance_custom_task_extension Resource - microsoft365wp"
subcategory: "MS Graph: Lifecycle workflows"
---

# microsoft365wp_identity_governance_custom_task_extension (Resource)

Defines the attributes of a customTaskExtension that allows you to integrate Lifecycle Workflows with Azure Logic Apps. While Lifecycle Workflows provide multiple built-in tasks (known as taskDefinitions) to automate common scenarios during the user lifecycle, you may eventually reach the limits of these built-in tasks. You can create a customTaskExtension that contains information about an Azure Logic app, and trigger the Azure Logic app with the built-in task "Run a custom task extension" that references the corresponding customTaskExtension.

For more information about using custom task extensions, refer to the links in the [see also](#related-content) section.

Also see [Microsoft docs for identityGovernance.customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta).

## Documentation Disclaimer

Please note that almost all information on this page has been sourced literally from the official Microsoft Graph API 
documentation and therefore is governed by Microsoft and not by the publishers of this provider.  
All supplements authored by the publishers of this provider have been explicitly marked as such.

## Example Usage

```terraform
terraform {
  required_providers {
    microsoft365wp = {
      source = "terraprovider/microsoft365wp"
    }
  }
}

# azurerm_logic_app_workflow etc. only
provider "azurerm" {
  resource_provider_registrations = "none" # This is only required when the User, Service Principal, or Identity running Terraform lacks the permissions to register Azure Resource Providers.
  features {}
}

/*
.env
export ARM_TENANT_ID='...'
export ARM_SUBSCRIPTION_ID='...'
export ARM_CLIENT_ID='...'
export ARM_CLIENT_SECRET='...'
*/


locals {
  resource_group_name     = "rg-tf-provider-helpers"
  logic_app_workflow_name = "logic-tf-provider-lifecycle-workflow-custom-extension-wait"
}

data "azurerm_client_config" "current" {}

data "azurerm_resource_group" "main" {
  name = local.resource_group_name
}

resource "azurerm_logic_app_workflow" "main" {
  resource_group_name = data.azurerm_resource_group.main.name
  name                = local.logic_app_workflow_name
  location            = data.azurerm_resource_group.main.location

  tags = { Purpose = "Azure AD Lifecycle Workflows" }

  identity { type = "SystemAssigned" }

  access_control {
    trigger {
      allowed_caller_ip_address_range = []
      open_authentication_policy {
        name = "AzureADLifecycleWorkflowsAuthPOPAuthPolicy"
        claim {
          name  = "appid"
          value = "ce79fdc4-cd1d-4ea5-8139-e74d7dbe0bb7" # hard coded
        }
        claim {
          name  = "iss"
          value = "https://sts.windows.net/${data.azurerm_client_config.current.tenant_id}/"
        }
        claim {
          name  = "m"
          value = "POST"
        }
        claim {
          name  = "p"
          value = "${data.azurerm_resource_group.main.id}/providers/Microsoft.Logic/workflows/${local.logic_app_workflow_name}"
        }
        claim {
          name  = "u"
          value = "management.azure.com"
        }
      }
    }
  }

}

resource "azurerm_logic_app_trigger_http_request" "main" {
  name         = "manual"
  logic_app_id = azurerm_logic_app_workflow.main.id

  schema = jsonencode(
    {
      properties = {
        data = {
          properties = {
            callbackUriPath = {
              description = "CallbackUriPath used for Resume Action"
              title       = "Data.CallbackUriPath"
              type        = "string"
            }
            subject = {
              properties = {
                displayName = {
                  description = "DisplayName of the Subject"
                  title       = "Subject.DisplayName"
                  type        = "string"
                }
                email = {
                  description = "Email of the Subject"
                  title       = "Subject.Email"
                  type        = "string"
                }
                id = {
                  description = "Id of the Subject"
                  title       = "Subject.Id"
                  type        = "string"
                }
                manager = {
                  properties = {
                    displayName = {
                      description = "DisplayName parameter for Manager"
                      title       = "Manager.DisplayName"
                      type        = "string"
                    }
                    email = {
                      description = "Mail parameter for Manager"
                      title       = "Manager.Mail"
                      type        = "string"
                    }
                    id = {
                      description = "Id parameter for Manager"
                      title       = "Manager.Id"
                      type        = "string"
                    }
                  }
                  type = "object"
                }
                userPrincipalName = {
                  description = "UserPrincipalName of the Subject"
                  title       = "Subject.UserPrincipalName"
                  type        = "string"
                }
              }
              type = "object"
            }
            task = {
              properties = {
                displayName = {
                  description = "DisplayName for Task Object"
                  title       = "Task.DisplayName"
                  type        = "string"
                }
                id = {
                  description = "Id for Task Object"
                  title       = "Task.Id"
                  type        = "string"
                }
              }
              type = "object"
            }
            taskProcessingResult = {
              properties = {
                createdDateTime = {
                  description = "CreatedDateTime for TaskProcessingResult Object"
                  title       = "TaskProcessingResult.CreatedDateTime"
                  type        = "string"
                }
                id = {
                  description = "Id for TaskProcessingResult Object"
                  title       = "TaskProcessingResult.Id"
                  type        = "string"
                }
              }
              type = "object"
            }
            workflow = {
              properties = {
                displayName = {
                  description = "DisplayName for Workflow Object"
                  title       = "Workflow.DisplayName"
                  type        = "string"
                }
                id = {
                  description = "Id for Workflow Object"
                  title       = "Workflow.Id"
                  type        = "string"
                }
                workflowVerson = {
                  description = "WorkflowVersion for Workflow Object"
                  title       = "Workflow.WorkflowVersion"
                  type        = "integer"
                }
              }
              type = "object"
            }
          }
          type = "object"
        }
        source = {
          description = "Context in which an event happened"
          title       = "Request.Source"
          type        = "string"
        }
        type = {
          description = "Value describing the type of event related to the originating occurrence."
          title       = "Request.Type"
          type        = "string"
        }
      }
      type = "object"
  })

}

resource "time_sleep" "spn_delay_after_create" {
  depends_on = [azurerm_logic_app_workflow.main]

  create_duration = "15s"
}

data "azuread_service_principal" "main" {
  object_id = one([for x in azurerm_logic_app_workflow.main.identity : x.principal_id if x.type == "SystemAssigned"])

  depends_on = [time_sleep.spn_delay_after_create]
}

resource "microsoft365wp_identity_governance_custom_task_extension" "test" {
  display_name = "TF Test 1"

  endpoint_configuration = {
    logic_app_trigger = {
      subscription_id         = data.azurerm_client_config.current.subscription_id
      resource_group_name     = azurerm_logic_app_workflow.main.resource_group_name
      logic_app_workflow_name = azurerm_logic_app_workflow.main.name
      # cut off url parameters, enforce (apparently mandatory) api version
      url = replace(azurerm_logic_app_trigger_http_request.main.callback_url, "/\\?.*$/", "?api-version=2016-10-01")
    }
  }

  callback_configuration = {
    task = {
      authorized_apps = [
        { "id" = data.azuread_service_principal.main.client_id },
      ]
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `display_name` (String) A unique string that identifies the custom task extension. Required. <br/> Supports `$filter`(`eq`, `ne`) and `$orderby`.
- `endpoint_configuration` (Attributes) Details for allowing the custom task extension to call the logic app. / Exposes the derived types used to configure the **endpointConfiguration** property of a custom extension. This abstract type can't be instantiated directly. In Lifecycle Workflows, its derived types are configured in the **endpointConfiguration** property of the [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta) resource. In Privileged Identity Management, they're configured in the **endpointConfiguration** property of the [roleManagementCustomCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/rolemanagementcustomcalloutextension?view=graph-rest-beta) resource. This abstract type is inherited by the following types:. Also see [Microsoft docs for customExtensionEndpointConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensionendpointconfiguration?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--endpoint_configuration))

### Optional

- `authentication_configuration` (Attributes) Configuration for securing the API call to the logic app. Required. <br/> Exposes the configuration for the **authenticationConfiguration** property of the derived types that inherit from the [customCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/customcalloutextension?view=graph-rest-beta) abstract type, including [roleManagementCustomCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/rolemanagementcustomcalloutextension?view=graph-rest-beta). This abstract type can't be instantiated directly. <br/> This abstract type is inherited by the following resource types: <br/> The type of token authentication used depends on the token security. If the token security value is normal, you use the [azureAdTokenAuthentication](https://learn.microsoft.com/en-us/graph/api/resources/azureadtokenauthentication?view=graph-rest-beta) resource type. If the value is Proof of Possession, you use the [azureAdPopTokenAuthentication](https://learn.microsoft.com/en-us/graph/api/resources/azureadpoptokenauthentication?view=graph-rest-beta) resource type. Also see [Microsoft docs for customExtensionAuthenticationConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensionauthenticationconfiguration?view=graph-rest-beta). <br/> The _provider_ default value is `{"azure_ad_pop_token":{}}`. <br> (see [below for nested schema](#nestedatt--authentication_configuration))
- `callback_configuration` (Attributes) The callback configuration for a custom task extension. <br/> Callback settings that define how long Microsoft Entra ID can wait for a resume signal for the callout that it made to the logic app. This abstract type is inherited by [customTaskExtensionCallbackConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextensioncallbackconfiguration?view=graph-rest-beta). In Lifecycle Workflows, the derived types of this object are configured in the **callbackConfiguration** property of the [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta) resource. <br/> In entitlement management, the derived types of this object are configured in the **callbackConfiguration** property of:. Also see [Microsoft docs for customExtensionCallbackConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensioncallbackconfiguration?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--callback_configuration))
- `client_configuration` (Attributes) HTTP connection settings that define how long Microsoft Entra ID can wait for a connection to a logic app, how many times you can retry a timed-out connection and the exception scenarios when retries are allowed. <br/> Defines connection settings that control how long Microsoft Entra ID waits for a response from an external app before it closes the connection. This object is configured in the **clientConfiguration** property of the [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta) and [roleManagementCustomCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/rolemanagementcustomcalloutextension?view=graph-rest-beta) resources. <br/> In entitlement management, this object is configured in the **clientConfiguration** property of:. Also see [Microsoft docs for customExtensionClientConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensionclientconfiguration?view=graph-rest-beta). <br/> The _provider_ default value is `{}`. <br> (see [below for nested schema](#nestedatt--client_configuration))
- `description` (String) Describes the purpose of the custom task extension for administrative use. Optional. <br/> The _provider_ default value is `""`.
- `reply_mode` (String) Specifies how the custom task extension replies to the lifecycle workflows service. <br/> _Provider_ allowed values are: `none`, `callback`, `response`, `unknownFutureValue`. The _provider_ default value is `"none"`.

### Read-Only

- `created_by` (Attributes) The unique identifier of the Microsoft Entra user that created the custom task extension. <br/> Supports `$filter`(`eq`, `ne`) and `$expand`. <br/> Represents a Microsoft Entra object. The **directoryObject** type is the base type for the following directory entity types generally referred to as directory objects:. Also see [Microsoft docs for directoryObject](https://learn.microsoft.com/en-us/graph/api/resources/directoryobject?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--created_by))
- `created_date_time` (String) When the custom task extension was created. <br/> Supports `$filter`(`lt`, `le`, `gt`, `ge`, `eq`, `ne`) and `$orderby`.
- `id` (String) Supports `$filter`(`eq`, `ne`) and `$orderby`.
- `last_modified_by` (Attributes) The unique identifier of the Microsoft Entra user that modified the custom task extension last. <br/> Supports `$filter`(`eq`, `ne`) and `$expand`. <br/> Represents a Microsoft Entra object. The **directoryObject** type is the base type for the following directory entity types generally referred to as directory objects:. Also see [Microsoft docs for directoryObject](https://learn.microsoft.com/en-us/graph/api/resources/directoryobject?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--last_modified_by))
- `last_modified_date_time` (String) When the custom extension was last modified. <br/> Supports `$filter`(`lt`, `le`, `gt`, `ge`, `eq`, `ne`) and `$orderby`.

<a id="nestedatt--endpoint_configuration"></a>
### Nested Schema for `endpoint_configuration`

Optional:

- `http_request` (Attributes) Defines the HTTP endpoint that Microsoft Entra ID calls for a custom extension, such as a [roleManagementCustomCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/rolemanagementcustomcalloutextension?view=graph-rest-beta). Also see [Microsoft docs for httpRequestEndpoint](https://learn.microsoft.com/en-us/graph/api/resources/httprequestendpoint?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--endpoint_configuration--http_request))
- `logic_app_trigger` (Attributes) The configuration details for the logic app's endpoint that is associated with a [custom access package workflow extension](https://learn.microsoft.com/en-us/graph/api/resources/customaccesspackageworkflowextension?view=graph-rest-beta). Derived from the [customExtensionEndpointConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensionendpointconfiguration?view=graph-rest-beta) abstract type. <br/> This object is configured in the **endpointConfiguration** property of the [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta) resource. Also see [Microsoft docs for logicAppTriggerEndpointConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/logicapptriggerendpointconfiguration?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--endpoint_configuration--logic_app_trigger))

<a id="nestedatt--endpoint_configuration--http_request"></a>
### Nested Schema for `endpoint_configuration.http_request`

Required:

- `target_url` (String) The URL of the HTTP endpoint that Microsoft Entra ID calls for the custom extension.


<a id="nestedatt--endpoint_configuration--logic_app_trigger"></a>
### Nested Schema for `endpoint_configuration.logic_app_trigger`

Required:

- `logic_app_workflow_name` (String) The name of the logic app.
- `resource_group_name` (String) The Azure resource group name for the logic app.
- `subscription_id` (String) Identifier of the Azure subscription for the logic app.

Optional:

- `url` (String) The URL to the logic app endpoint that will be triggered. Only required for app-only token scenarios where app is creating a [customCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/customcalloutextension?view=graph-rest-beta) without a signed-in user.



<a id="nestedatt--authentication_configuration"></a>
### Nested Schema for `authentication_configuration`

Optional:

- `azure_ad_pop_token` (Attributes) Defines the Proof Of Possession (PoP) token authentication model to authenticate a logic app with a:. Also see [Microsoft docs for azureAdPopTokenAuthentication](https://learn.microsoft.com/en-us/graph/api/resources/azureadpoptokenauthentication?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--authentication_configuration--azure_ad_pop_token))
- `azure_ad_token` (Attributes) Defines the Microsoft Entra application used to authenticate an external app with a [customAccessPackageWorkflowExtension](https://learn.microsoft.com/en-us/graph/api/resources/customaccesspackageworkflowextension?view=graph-rest-beta), a [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta), or a [roleManagementCustomCalloutExtension](https://learn.microsoft.com/en-us/graph/api/resources/rolemanagementcustomcalloutextension?view=graph-rest-beta). This object is configured in the **authenticationConfiguration** property of those resources. Only the app ID or identifier URI of the application is required. Derived from [customExtensionAuthenticationConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/customextensionauthenticationconfiguration?view=graph-rest-beta). Also see [Microsoft docs for azureAdTokenAuthentication](https://learn.microsoft.com/en-us/graph/api/resources/azureadtokenauthentication?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--authentication_configuration--azure_ad_token))

<a id="nestedatt--authentication_configuration--azure_ad_pop_token"></a>
### Nested Schema for `authentication_configuration.azure_ad_pop_token`


<a id="nestedatt--authentication_configuration--azure_ad_token"></a>
### Nested Schema for `authentication_configuration.azure_ad_token`

Required:

- `resource_id` (String) The app ID or identifier URI of the Microsoft Entra application used to authenticate calls to the external app.



<a id="nestedatt--callback_configuration"></a>
### Nested Schema for `callback_configuration`

Optional:

- `task` (Attributes) Defines if, and in, which time span a callback is expected from the Azure Logic App. This object is configured in the **callbackConfiguration** property of the [customTaskExtension](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextension?view=graph-rest-beta) resource. Also see [Microsoft docs for identityGovernance.customTaskExtensionCallbackConfiguration](https://learn.microsoft.com/en-us/graph/api/resources/identitygovernance-customtaskextensioncallbackconfiguration?view=graph-rest-beta). <br> (see [below for nested schema](#nestedatt--callback_configuration--task))
- `timeout_duration` (String) The maximum duration in ISO 8601 format that Microsoft Entra ID will wait for a resume action for the callout it sent to the logic app. The valid range for custom extensions in lifecycle workflows is five minutes to three hours. The valid range for custom extensions in entitlement management is between 5 minutes and 14 days. For example, `PT3H` refers to three hours, `P3D` refers to three days, `PT10M` refers to ten minutes. <br/> The _provider_ default value is `"PT30M"`.

<a id="nestedatt--callback_configuration--task"></a>
### Nested Schema for `callback_configuration.task`

Optional:

- `authorized_apps` (Attributes Set) A collection of unique identifiers or **appIds** of the applications that are allowed to [resume](https://learn.microsoft.com/en-us/graph/api/identitygovernance-taskprocessingresult-resume?view=graph-rest-beta) a task processing result. / Represents an application. Any application that outsources authentication to Microsoft Entra ID must be registered in the Microsoft identity platform. Application registration involves telling Microsoft Entra ID about your application, including the URL where it's located, the URL to send replies after authentication, the URI to identify your application, and more. Also see [Microsoft docs for application](https://learn.microsoft.com/en-us/graph/api/resources/application?view=graph-rest-beta). <br/> The _provider_ default value is `[]`. <br> (see [below for nested schema](#nestedatt--callback_configuration--task--authorized_apps))

<a id="nestedatt--callback_configuration--task--authorized_apps"></a>
### Nested Schema for `callback_configuration.task.authorized_apps`

Required:

- `id` (String) Unique identifier for the application object. This property is referred to as **Object ID** in the Microsoft Entra admin center. Key. Not nullable. Read-only. Supports `$filter` (`eq`, `ne`, `not`, `in`).




<a id="nestedatt--client_configuration"></a>
### Nested Schema for `client_configuration`

Optional:

- `maximum_retries` (Number) The maximum number of retries that Microsoft Entra ID makes to the external API. For a **roleManagementCustomCalloutExtension**, the valid range is from `0` through `5`. For other custom extensions, values of `0` or `1` are supported. If `null`, the default for the service applies. <br/> The _provider_ default value is `1`.
- `timeout_in_milliseconds` (Number) The maximum duration in milliseconds that Microsoft Entra ID waits for a response from the external app before it closes the connection. For a **roleManagementCustomCalloutExtension**, the valid range is from `1000` through `60000` milliseconds. For other custom extensions, the valid range is from `200` through `2000` milliseconds. If `null`, the default for the service applies. <br/> The _provider_ default value is `1000`.


<a id="nestedatt--created_by"></a>
### Nested Schema for `created_by`

Read-Only:

- `id` (String) The unique identifier for the object. For example, 12345678-9abc-def0-1234-56789abcde. The value of the **id** property is often but not exclusively in the form of a GUID; treat it as an opaque identifier and do not rely on it being a GUID. Key. Not nullable. Read-only.


<a id="nestedatt--last_modified_by"></a>
### Nested Schema for `last_modified_by`

Read-Only:

- `id` (String) The unique identifier for the object. For example, 12345678-9abc-def0-1234-56789abcde. The value of the **id** property is often but not exclusively in the form of a GUID; treat it as an opaque identifier and do not rely on it being a GUID. Key. Not nullable. Read-only.

## Import

Import is supported using an `import` block (or the `terraform import` command) with the value of `id`:

```terraform
import {
  to = microsoft365wp_identity_governance_custom_task_extension.example
  id = "<id>"
}
```
