# A template with only the required arguments.
resource "auth0_organization_template" "minimal" {
  name                                = "my-minimal-template"
  organization_deletion_behavior      = "allow"
  enforce_permission_ceiling          = false
  enforce_self_assignment_restriction = false
}

# A template that sets every argument.
resource "auth0_connection_profile" "my_profile" {
  name = "my-connection-profile"
}

resource "auth0_role" "org_admin" {
  name = "my-org-admin"
}

resource "auth0_user_attribute_profile" "my_user_attribute_profile" {
  name = "my-user-attribute-profile"

  user_attributes {
    name             = "email"
    description      = "User's email address"
    label            = "Email"
    profile_required = true
    auth0_mapping    = "email"
  }
}

resource "auth0_client" "invitation_landing" {
  name = "my-invitation-landing-client"
}

resource "auth0_organization_template" "my_template" {
  name                                = "my-template"
  is_default                          = false
  organization_deletion_behavior      = "allow_if_empty"
  connection_deletion_behavior        = "allow_if_empty"
  enforce_permission_ceiling          = true
  enforce_self_assignment_restriction = true
  connection_profile_id               = auth0_connection_profile.my_profile.id
  user_attribute_profile_id           = auth0_user_attribute_profile.my_user_attribute_profile.id
  invitation_landing_client_id        = auth0_client.invitation_landing.id
  allowed_strategies                  = ["oidc", "samlp"]
  admin_roles_assignment              = [auth0_role.org_admin.id]

  use_for_organization_discovery {
    default_value  = false
    allowed_values = [false]
  }

  third_party_client_access {
    default_value  = "block"
    allowed_values = ["block"]
  }
}
