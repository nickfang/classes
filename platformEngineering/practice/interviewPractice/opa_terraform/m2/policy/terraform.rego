# file: policy/terraform.rego
package main

import rego.v1

# conftest collects every `deny` message; any message = failure.
deny contains msg if {
   some rc in input.resource_changes
   rc.type == "google_compute_firewall"
   some cidr in rc.change.after.source_ranges
   cidr == "0.0.0.0/0"
   msg := sprintf("firewall %q allows ingress from 0.0.0.0/0", [rc.address])
}
