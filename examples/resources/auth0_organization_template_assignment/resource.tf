resource "auth0_organization_template" "my_template" {
  name                                = "my-template"
  organization_deletion_behavior      = "allow"
  enforce_permission_ceiling          = false
  enforce_self_assignment_restriction = false
}

resource "auth0_organization" "acme" {
  name         = "acme"
  display_name = "Acme Inc."
}

# Use a reference for `template_id`, so Terraform removes the assignment before the template.
resource "auth0_organization_template_assignment" "my_assignment" {
  organization_id = auth0_organization.acme.id
  template_id     = auth0_organization_template.my_template.id
}
