terraform {
  required_providers {
    microsoft365wp = {
      source = "terraprovider/microsoft365wp"
    }
  }
}

/*
.env
export ARM_TENANT_ID='...'
export ARM_CLIENT_ID='...'
export ARM_CLIENT_SECRET='...'
*/


variable "device_configuration_id" {
  description = "Id of a policy (deviceManagement/deviceConfigurations) that is managed outside of this provider"
  type        = string
}


resource "microsoft365wp_device_configuration_assignment" "include" {
  device_configuration_id = var.device_configuration_id
  target                  = { group = { group_id = "298fded6-b252-4166-a473-f405e935f58d" } }
}

resource "microsoft365wp_device_configuration_assignment" "exclude" {
  device_configuration_id = var.device_configuration_id
  target                  = { exclusion_group = { group_id = "62e39046-aad3-4423-98e0-b486e3538aff" } }
}
