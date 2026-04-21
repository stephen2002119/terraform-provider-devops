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

resource "devops_dev" "test" {
  name = "Funny Insects"
}

output "test_dev" {
  value = devops_dev.test
}
