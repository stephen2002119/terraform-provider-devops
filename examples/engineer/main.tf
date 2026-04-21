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

resource "devops_engineer" "test" {
  name = "Bill J Clinton"
  email = "billyboy@bluedresses.com"
}

output "test_engineer" {
  value = devops_engineer.test
}
