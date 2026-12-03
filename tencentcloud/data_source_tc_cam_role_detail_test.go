package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamRoleDetailDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-role-detail-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamRoleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamRoleDetailDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_role_detail.foo", "role_info.0.role_id"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_role_detail.foo", "role_info.0.role_name"),
				),
			},
		},
	})
}

func testAccCamRoleDetailDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_role" "test" {
  name          = "%s"
  description   = "role detail data source"
  console_login = false
  document      = <<EOF
{
  "version": "2.0",
  "statement": [
    {
      "action": ["sts:AssumeRole"],
      "effect": "allow",
      "principal": {
        "qcs": ["qcs::cam::uin/100000000001:uin/100000000001"]
      }
    }
  ]
}
EOF
}

data "tencentcloudenterprise_cam_role_detail" "foo" {
  role_name = tencentcloudenterprise_cam_role.test.name
}
`, name)
}
