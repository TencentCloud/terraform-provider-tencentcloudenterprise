package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamGroupMembershipsDataSource_basic(t *testing.T) {
	rName := fmt.Sprintf("tf-mem-ds-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamGroupMembershipDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamGroupMembershipsDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCamGroupExists("tencentcloudenterprise_cam_group_membership.membership"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_cam_group_memberships.memberships", "membership_list.#", "1"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_group_memberships.memberships", "membership_list.0.group_id"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_cam_group_memberships.memberships", "membership_list.0.user_ids.#", "1"),
				),
			},
		},
	})
}

func testAccCamGroupMembershipsDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_user" "test" {
  name          = "%s"
  remark        = "membership data source"
  use_api       = false
  console_login = false
  force_delete  = true
}

resource "tencentcloudenterprise_cam_group" "test" {
  name   = "%s"
  remark = "membership data source"
}

resource "tencentcloudenterprise_cam_group_membership" "membership" {
  group_id   = tencentcloudenterprise_cam_group.test.id
  user_names = [tencentcloudenterprise_cam_user.test.name]
}

data "tencentcloudenterprise_cam_group_memberships" "memberships" {
  group_id = tencentcloudenterprise_cam_group_membership.membership.group_id
}
`, name, name)
}
