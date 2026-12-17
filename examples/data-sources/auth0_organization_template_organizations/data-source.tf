# The IDs of the organizations that are assigned an organization template.
data "auth0_organization_template_organizations" "my_template" {
  template_id = "ort_xxxxxxxxxxxxxxxxxxxxxx"
}
