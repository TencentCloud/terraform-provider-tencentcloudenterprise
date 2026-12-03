package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamPoliciesDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-policy-ds-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamPolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamPoliciesDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.#"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.name"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.description"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.attachments"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.create_time"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.create_mode"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_policies.policies", "policy_list.0.policy_id"),
				),
			},
		},
	})
}

func testAccCamPoliciesDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_policy" "test" {
  name        = "%s"
  description = "policy data source"
  document    = jsonencode({
    version = "2.0"
    statement = [{
      effect   = "allow"
      action   = ["name/cvm:DescribeInstances"]
      resource = ["*"]
    }]
  })
}

data "tencentcloudenterprise_cam_policies" "policies" {
  name = tencentcloudenterprise_cam_policy.test.name
}
`, name)
}
