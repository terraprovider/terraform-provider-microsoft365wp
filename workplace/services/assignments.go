package services

import (
	"fmt"
	"terraform-provider-microsoft365wp/workplace/generic"
	"terraform-provider-microsoft365wp/workplace/wpschema/wpdefaultvaluemodifier"
	"terraform-provider-microsoft365wp/workplace/wpschema/wpplanmodifier"
	"terraform-provider-microsoft365wp/workplace/wpschema/wpvalidator"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var deviceAndAppManagementAssignment = schema.SetNestedAttribute{
	Optional: true,
	NestedObject: schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{ // ...Assignment
			// We cannot include any computed attributes here as SetUnknownValuesFromResourceModel will fail if values
			// are unknown on multiple levels (e.g. here and also inside `target`).
			"target": deviceAndAppManagementAssignmentTarget,
		},
	},
	Computed: true,
	PlanModifiers: []planmodifier.Set{
		wpdefaultvaluemodifier.SetDefaultValueEmpty(),
	},
	MarkdownDescription: `The list of assignments.`,
}

var deviceAndAppManagementAssignmentTarget = schema.SingleNestedAttribute{
	Required: true,
	Attributes: map[string]schema.Attribute{ // deviceAndAppManagementAssignmentTarget
		"filter_id": schema.StringAttribute{
			Optional: true,
			Validators: []validator.String{
				wpvalidator.TranslateValueToTerraformOnly([]wpvalidator.TranslationTuple{{GraphValue: "00000000-0000-0000-0000-000000000000", TerraformValue: tftypes.NewValue(tftypes.String, nil)}}),
			},
			Description:         `deviceAndAppManagementAssignmentFilterId`, // custom MS Graph attribute name
			MarkdownDescription: "The ID of the filter for the target assignment.",
		},
		"filter_type": schema.StringAttribute{
			Optional: true,
			Validators: []validator.String{
				stringvalidator.OneOf("none", "include", "exclude"),
			},
			PlanModifiers:       []planmodifier.String{wpdefaultvaluemodifier.StringDefaultValue("none")},
			Computed:            true,
			Description:         `deviceAndAppManagementAssignmentFilterType`, // custom MS Graph attribute name
			MarkdownDescription: "The type of filter of the target assignment i.e. Exclude or Include. / Represents type of the assignment filter. <br/> _Provider_ allowed values are: `none` (Default value. Do not use.), `include` (Indicates in-filter, rule matching will offer the payload to devices.), `exclude` (Indicates out-filter, rule matching will not offer the payload to devices.). The _provider_ default value is `\"none\"`.",
		},
		"all_devices": generic.OdataDerivedTypeNestedAttributeRs{
			DerivedType: "#microsoft.graph.allDevicesAssignmentTarget",
			SingleNestedAttribute: schema.SingleNestedAttribute{
				Optional:   true,
				Attributes: map[string]schema.Attribute{ // allDevicesAssignmentTarget
				},
				Validators: []validator.Object{
					deviceAndAppManagementAssignmentTargetDeviceAndAppManagementAssignmentTargetValidator,
				},
				MarkdownDescription: "Represents an assignment to all managed devices in the tenant. Also see [Microsoft docs for allDevicesAssignmentTarget](https://learn.microsoft.com/en-us/graph/api/resources/intune-shared-alldevicesassignmenttarget?view=graph-rest-beta). <br> ",
			},
		},
		"all_licensed_users": generic.OdataDerivedTypeNestedAttributeRs{
			DerivedType: "#microsoft.graph.allLicensedUsersAssignmentTarget",
			SingleNestedAttribute: schema.SingleNestedAttribute{
				Optional:   true,
				Attributes: map[string]schema.Attribute{ // allLicensedUsersAssignmentTarget
				},
				Validators: []validator.Object{
					deviceAndAppManagementAssignmentTargetDeviceAndAppManagementAssignmentTargetValidator,
				},
				MarkdownDescription: "Represents an assignment to all licensed users in the tenant. Also see [Microsoft docs for allLicensedUsersAssignmentTarget](https://learn.microsoft.com/en-us/graph/api/resources/intune-shared-alllicensedusersassignmenttarget?view=graph-rest-beta). <br> ",
			},
		},
		"exclusion_group": generic.OdataDerivedTypeNestedAttributeRs{
			DerivedType: "#microsoft.graph.exclusionGroupAssignmentTarget",
			SingleNestedAttribute: schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{ // exclusionGroupAssignmentTarget
					"group_id": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "The group Id that is the target of the assignment.",
					},
				},
				Validators: []validator.Object{
					deviceAndAppManagementAssignmentTargetDeviceAndAppManagementAssignmentTargetValidator,
				},
				MarkdownDescription: "Represents a group that should be excluded from an assignment. Also see [Microsoft docs for exclusionGroupAssignmentTarget](https://learn.microsoft.com/en-us/graph/api/resources/intune-shared-exclusiongroupassignmenttarget?view=graph-rest-beta). <br> ",
			},
		},
		"group": generic.OdataDerivedTypeNestedAttributeRs{
			DerivedType: "#microsoft.graph.groupAssignmentTarget",
			SingleNestedAttribute: schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{ // groupAssignmentTarget
					"group_id": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "The group Id that is the target of the assignment.",
					},
				},
				Validators: []validator.Object{
					deviceAndAppManagementAssignmentTargetDeviceAndAppManagementAssignmentTargetValidator,
				},
				MarkdownDescription: "Represents an assignment to a group. Also see [Microsoft docs for groupAssignmentTarget](https://learn.microsoft.com/en-us/graph/api/resources/intune-shared-groupassignmenttarget?view=graph-rest-beta). <br> ",
			},
		},
	},
	MarkdownDescription: "Base type for assignment targets. <br/> Also see [Microsoft docs for deviceAndAppManagementAssignmentTarget](https://learn.microsoft.com/en-us/graph/api/resources/intune-shared-deviceandappmanagementassignmenttarget?view=graph-rest-beta).",
}

var deviceAndAppManagementAssignmentTargetDeviceAndAppManagementAssignmentTargetValidator = wpvalidator.ExactlyOneOfSiblings(
	"all_devices",
	"all_licensed_users",
	"exclusion_group",
	"group",
)

// GetAssignmentChildResource returns a resource for single assignments of parentResource. modifySchemaFuncs can adapt the
// schema, e.g. to add attributes that only the assignments of this parent have.
func GetAssignmentChildResource(parentResource *generic.GenericResource, singleItemUseODataFilter bool,
	modifySchemaFuncs ...func(*schema.Schema)) generic.GenericResource {

	parentIdFieldName := fmt.Sprintf("%s_id", parentResource.TypeNameSuffix)

	attributes := map[string]schema.Attribute{ // deviceConfigurationAssignment
		parentIdFieldName: schema.StringAttribute{
			Required: true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"id": schema.StringAttribute{
			Computed:            true,
			PlanModifiers:       []planmodifier.String{wpplanmodifier.StringUseStateForUnknown()},
			MarkdownDescription: "The key of the assignment.",
		},
		"source": schema.StringAttribute{
			Computed:            true,
			Validators:          []validator.String{stringvalidator.OneOf("direct", "policySets")},
			PlanModifiers:       []planmodifier.String{wpplanmodifier.StringUseStateForUnknown()},
			MarkdownDescription: "The source of the assignment. This property is read-only. / Represents source of assignment. <br/> _Provider_ allowed values are: `direct` (Direct indicates a direct assignment.), `policySets` (PolicySets indicates assignment was made via PolicySet assignment.).",
		},
		"source_id": schema.StringAttribute{
			Computed:            true,
			PlanModifiers:       []planmodifier.String{wpplanmodifier.StringUseStateForUnknown()},
			MarkdownDescription: "The identifier of the source of the assignment. This property is read-only.",
		},
	}

	targetAttribute := deviceAndAppManagementAssignmentTarget // copy it
	targetAttribute.PlanModifiers = append(targetAttribute.PlanModifiers, objectplanmodifier.RequiresReplace())
	attributes["target"] = targetAttribute

	specificSchema := schema.Schema{
		Attributes: attributes,
		// segments separated by " ||| ": description, docs subcategory and the "Import" docs section (as generated
		// by edmx2go for the other resources, see docs-templates-extra/resources.md.tmpl)
		MarkdownDescription: fmt.Sprintf("An assignment of a `microsoft365wp_%s`.", parentResource.TypeNameSuffix) +
			generic.GetSubcategorySuffixFromMarkdownDescription(parentResource.SpecificSchema.MarkdownDescription) +
			fmt.Sprintf(" ||| Import is supported using an `import` block (or the `terraform import` command) with the "+
				"values of `%[1]s`, `id`, separated by slashes:\n\n```terraform\nimport {\n  to = microsoft365wp_%[2]s_assignment.example\n"+
				"  id = \"<%[1]s>/<id>\"\n}\n```", parentIdFieldName, parentResource.TypeNameSuffix),
	}
	for _, f := range modifySchemaFuncs {
		f(&specificSchema)
	}

	return generic.GenericResource{
		TypeNameSuffix: fmt.Sprintf("%s_assignment", parentResource.TypeNameSuffix),
		SpecificSchema: specificSchema,
		AccessParams: generic.AccessParams{
			BaseUri: parentResource.AccessParams.BaseUri,
			ParentEntities: generic.ParentEntities{{
				ParentIdField: path.Root(parentIdFieldName),
				UriSuffix:     "assignments",
			}},
			ReadOptions: generic.ReadOptions{
				SingleItemUseODataFilter: singleItemUseODataFilter,
			},
		},
	}
}
