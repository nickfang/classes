# file: authz_test.rego
package authz

import rego.v1

test_alice_is_admin if {
   allow with input as {"user": "alice", "requested_role": "admin"}
      with data.role_grants as {"alice": ["admin"]}
}

test_bob_is_not_admin if {
   not allow with input as {"user": "bob", "requested_role": "admin"}
      with data.role_grants as {"bob": ["viewer"]}
}
