# file: authz.rego
package authz

import rego.v1

default allow := false

allow if {
   some role in data.role_grants[input.user] # data = who has what
   role == input.requested_role              # input = the live request
}
