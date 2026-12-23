package workloadidentityissuer

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
)

// subjectClaim is the claim name that every set of mappings must target.
const subjectClaim = "subject"

var errMissingSubjectMapping = fmt.Errorf("`mappings` must contain one mapping with `target_claim` set to %q", subjectClaim)

// NewResource will return a new auth0_workload_identity_issuer resource.
func NewResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createWorkloadIdentityIssuer,
		ReadContext:   readWorkloadIdentityIssuer,
		UpdateContext: updateWorkloadIdentityIssuer,
		DeleteContext: deleteWorkloadIdentityIssuer,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: validateMappings,
		Description: "With this resource, you can manage workload identity issuers. " +
			"A workload identity issuer is a token issuer that Auth0 trusts when a client " +
			"authenticates with Workload Federation. (EA only)",
		Schema: map[string]*schema.Schema{
			"display_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The name of the issuer that Auth0 shows in its tools. (EA only)",
			},
			"issuer": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.IsURLWithHTTPS,
				Description: "The HTTPS URL of the token issuer. It is the value of the `iss` claim " +
					"in the tokens of the workload. The URL must be unique in the tenant. (EA only)",
			},
			"jwks_uri": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.IsURLWithHTTPS,
				Description: "The HTTPS URL of the JSON Web Key Set that Auth0 uses to verify " +
					"the tokens of the issuer. (EA only)",
			},
			"mappings": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				MaxItems: 10,
				Description: "The mappings from the claims in the token of the workload to the claims that the rules of a client use. " +
					"When mappings is specified, at least one mapping must set `target_claim` to `subject`. " +
					"If mappings is omitted when creating an issuer, Auth0 applies the default mapping from `sub` to `subject`. " +
					"Removing mappings from the configuration of an existing issuer does not change its mappings. " +
					"To remove all other mappings when updating an issuer, configure only the default mapping. (EA only)",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"source_claim": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringLenBetween(1, 256),
							Description:  "The name of the claim in the token that the workload presents.",
						},
						"target_claim": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringLenBetween(1, 256),
							Description: "The name the claim takes in Auth0. The rules of a client use this name. " +
								"Each `target_claim` must be unique.",
						},
					},
				},
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the issuer was created.",
			},
			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the issuer was last updated.",
			},
		},
	}
}

// validateMappings rejects mappings that have no `subject` target at plan time. The API accepts such a request,
// but it adds a `sub` to `subject` mapping to the stored array. The next read then returns one more mapping than
// the configuration has, so every plan shows a diff. Hence a `subject` claim is made required for non-empty mapping
// in provider.
func validateMappings(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	return checkSubjectMapping(diff.GetRawConfig().GetAttr("mappings"))
}

// checkSubjectMapping returns an error when mappings are set and no mapping targets the subject claim.
// The check is skipped when the value is not known yet.
func checkSubjectMapping(mappings cty.Value) error {
	if !mappings.IsKnown() || mappings.IsNull() || mappings.LengthInt() == 0 {
		return nil
	}

	for iterator := mappings.ElementIterator(); iterator.Next(); {
		_, mapping := iterator.Element()

		target := mapping.GetAttr("target_claim")
		if !target.IsKnown() {
			return nil
		}

		if !target.IsNull() && target.AsString() == subjectClaim {
			return nil
		}
	}

	return errMissingSubjectMapping
}

func createWorkloadIdentityIssuer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	request, err := expandWorkloadIdentityIssuerCreate(data)
	if err != nil {
		return diag.FromErr(err)
	}

	issuer, err := apiv3.WorkloadIdentityIssuers.Create(ctx, request)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(issuer.GetID())

	return readWorkloadIdentityIssuer(ctx, data, meta)
}

func readWorkloadIdentityIssuer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	issuer, err := apiv3.WorkloadIdentityIssuers.Get(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError("auth0_workload_identity_issuer", data, err)
	}

	return flattenWorkloadIdentityIssuer(data, issuer)
}

func updateWorkloadIdentityIssuer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	request, err := expandWorkloadIdentityIssuerUpdate(data)
	if err != nil {
		return diag.FromErr(err)
	}

	if _, err := apiv3.WorkloadIdentityIssuers.Update(ctx, data.Id(), request); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return readWorkloadIdentityIssuer(ctx, data, meta)
}

func deleteWorkloadIdentityIssuer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	if err := apiv3.WorkloadIdentityIssuers.Delete(ctx, data.Id()); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return nil
}
