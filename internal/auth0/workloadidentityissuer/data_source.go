package workloadidentityissuer

import (
	"context"
	"errors"
	"fmt"

	managementv3 "github.com/auth0/go-auth0/v3/management"
	managementv3client "github.com/auth0/go-auth0/v3/management/client"
	"github.com/auth0/go-auth0/v3/management/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// NewDataSource will return a new auth0_workload_identity_issuer data source.
func NewDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readWorkloadIdentityIssuerForDataSource,
		Description: "Data source to retrieve a workload identity issuer by `issuer_id` or by `issuer`. (EA only)",
		Schema:      dataSourceSchema(),
	}
}

func dataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := internalSchema.TransformResourceToDataSource(NewResource().Schema)

	dataSourceSchema["issuer_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		ExactlyOneOf: []string{"issuer_id", "issuer"},
		Description:  "The ID of the workload identity issuer. Set either `issuer_id` or `issuer`. (EA only)",
	}

	dataSourceSchema["issuer"].Optional = true
	dataSourceSchema["issuer"].ExactlyOneOf = []string{"issuer_id", "issuer"}
	dataSourceSchema["issuer"].Description = "The HTTPS URL of the token issuer. Set either `issuer_id` or `issuer`. (EA only)"

	return dataSourceSchema
}

func readWorkloadIdentityIssuerForDataSource(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	var (
		issuer *managementv3.WorkloadIdentityIssuer
		err    error
	)

	if issuerID := data.Get("issuer_id").(string); issuerID != "" {
		issuer, err = apiv3.WorkloadIdentityIssuers.Get(ctx, issuerID)
	} else {
		issuer, err = findIssuerByURL(ctx, apiv3, data.Get("issuer").(string))
	}
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(issuer.GetID())

	if err := data.Set("issuer_id", issuer.GetID()); err != nil {
		return diag.FromErr(err)
	}

	return flattenWorkloadIdentityIssuer(data, issuer)
}

// findIssuerByURL lists the issuers of the tenant and returns the one with the given issuer URL.
func findIssuerByURL(ctx context.Context, apiv3 *managementv3client.Management, issuerURL string) (*managementv3.WorkloadIdentityIssuer, error) {
	page, err := apiv3.WorkloadIdentityIssuers.List(ctx, &managementv3.ListWorkloadIdentityIssuersRequestParameters{})
	if err != nil {
		return nil, err
	}

	for {
		for _, issuer := range page.Results {
			if issuer.GetIssuer() == issuerURL {
				return issuer, nil
			}
		}

		if page.RawResponse.Done {
			break
		}

		page, err = page.GetNextPage(ctx)
		if page == nil && err == nil {
			break
		}
		if err != nil {
			if errors.Is(err, core.ErrNoPages) {
				break
			}

			return nil, err
		}
	}

	return nil, fmt.Errorf("no workload identity issuer found with issuer %q", issuerURL)
}
