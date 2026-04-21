package provider

import (
    "testing"

    "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEngineerResource(t *testing.T) {
    resource.Test(t, resource.TestCase{
        ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
        Steps: []resource.TestStep{
            // Create and Read testing
            {
                Config: providerConfig + `
resource "devops_engineer" "test" {
  name = "Bill J Clinton"
  email = "billyboy@bluedresses.com"
}
`,
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttr("devops_engineer.test", "name", "Bill J Clinton"),
                    resource.TestCheckResourceAttr("devops_engineer.test", "email", "billyboy@bluedresses.com"),
                ),
            },
            // ImportState testing
            {
                ResourceName:      "devops_engineer.test",
                ImportState:       true,
                ImportStateVerify: true,
                // The last_updated attribute does not exist in the HashiCups
                // API, therefore there is no value for it during import.
                ImportStateVerifyIgnore: []string{"last_updated"},
            },
            // Update and Read testing
            {
                Config: providerConfig + `
resource "devops_engineer" "test" {
  name = "Bill Clinton"
  email = "billyboy@bluedresses.org"
}
`,
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttr("devops_engineer.test", "name", "Bill Clinton"),
                    resource.TestCheckResourceAttr("devops_engineer.test", "email", "billyboy@bluedresses.org"),
                ),
            },
            // Delete testing automatically occurs in TestCase
        },
    })
}
