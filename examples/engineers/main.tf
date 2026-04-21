terraform {
  required_providers {
    devops = {
      source = "dev.local/stephen/devops"
    }
  }
}

provider "devops" {
  host     = "http://localhost:8080"
}

data "devops_engineers" "test" {}

output "test_engineers" {
  value = data.devops_engineers.test
}

