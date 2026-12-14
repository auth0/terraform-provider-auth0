# An organization template can be read by its ID.
data "auth0_organization_template" "my_template" {
  template_id = "ort_xxxxxxxxxxxxxxxxxxxxxx"
}
