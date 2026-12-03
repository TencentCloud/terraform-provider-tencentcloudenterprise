package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamRolesDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-role-ds-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamRoleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamRolesDatasourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_cam_roles.roles", "role_list.#", "1"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.role_id"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.name"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.description"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.console_login"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.create_time"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.update_time"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_roles.roles", "role_list.0.document"),
				),
			},
		},
	})
}

func testAccCamRolesDatasourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_role" "test" {
  name          = "%s"
  description   = "role data source"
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

data "tencentcloudenterprise_cam_roles" "roles" {
  name = tencentcloudenterprise_cam_role.test.name
}
`, name)
}
