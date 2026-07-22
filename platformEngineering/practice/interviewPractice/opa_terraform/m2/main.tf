# file: main.tf (GCP example, on-theme for the interview)
terraform {
   required_providers {
      google = {
         source = "hashicorp/google"
      }
   }
}

provider "google" {
   project = "demo-project"
   region = "us-central1"
   access_token = "fake-token-for-offline-plan"
}

resource "google_compute_firewall" "bad" {
   name = "allow-all"
   network = "default"
   allow {
      protocol = "tcp"
      ports = ["22"]
   }
   source_ranges = ["0.0.0.0/0"] # the world can ssh in - policy should reject this.
}
