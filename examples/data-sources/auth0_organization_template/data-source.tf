# An organization template can be read by its ID.
data "auth0_organization_template" "my_template" {
  template_id = "ort_xxxxxxxxxxxxxxxxxxxxxx"
}

# The template that is assigned to an organization can be read by the ID of the organization.
data "auth0_organization_template" "by_organization" {
  organization_id = "org_xxxxxxxxxxxxxxxx"
}
