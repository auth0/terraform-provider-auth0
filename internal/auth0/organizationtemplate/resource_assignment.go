package organizationtemplate

import (
	"context"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
)

const assignmentResourceType = "auth0_organization_template_assignment"

// NewAssignmentResource will return a new auth0_organization_template_assignment resource.
func NewAssignmentResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createOrganizationTemplateAssignment,
		ReadContext:   readOrganizationTemplateAssignment,
		UpdateContext: updateOrganizationTemplateAssignment,
		DeleteContext: deleteOrganizationTemplateAssignment,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "With this resource, you can assign an organization template to an organization. " +
			"An organization uses one template at a time. Destroying the resource removes the template that " +
			"the organization uses at that time. (EA only)",
		Schema: map[string]*schema.Schema{
			"organization_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The ID of the organization to assign the template to.",
			},
			"template_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The ID of the organization template to assign.",
			},
		},
	}
}

func createOrganizationTemplateAssignment(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	organizationID := data.Get("organization_id").(string)
	templateID := data.Get("template_id").(string)

	if err := apiv3.Organizations.OrganizationTemplate.AssignOrganizationTemplate(ctx, organizationID, templateID); err != nil {
		return diag.FromErr(err)
	}

	data.SetId(organizationID)

	return readOrganizationTemplateAssignment(ctx, data, meta)
}

func readOrganizationTemplateAssignment(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	template, err := apiv3.Organizations.OrganizationTemplate.Get(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError(assignmentResourceType, data, err)
	}

	result := multierror.Append(
		data.Set("organization_id", data.Id()),
		data.Set("template_id", template.GetID()),
	)

	return diag.FromErr(result.ErrorOrNil())
}

func updateOrganizationTemplateAssignment(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	// Assigning a template replaces the template that the organization uses.
	if data.HasChange("template_id") {
		templateID := data.Get("template_id").(string)

		if err := apiv3.Organizations.OrganizationTemplate.AssignOrganizationTemplate(ctx, data.Id(), templateID); err != nil {
			return diag.FromErr(err)
		}
	}

	return readOrganizationTemplateAssignment(ctx, data, meta)
}

func deleteOrganizationTemplateAssignment(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	// The refresh before a destroy sets template_id to the template that the organization uses now, so
	// this removes that template. The API removes the assignment only when the template matches.
	err := apiv3.Organizations.OrganizationTemplate.UnassignOrganizationTemplate(ctx, data.Id(), data.Get("template_id").(string))

	return diag.FromErr(internalError.HandleAPIError(data, err))
}
