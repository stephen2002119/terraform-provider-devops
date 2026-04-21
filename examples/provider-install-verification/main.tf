terraform {
  required_providers {
    devops = {
      source = "dev.local/stephen/devops"
    }
  }
}

provider "devops" {}

data "devops_engineers" "example" {}
