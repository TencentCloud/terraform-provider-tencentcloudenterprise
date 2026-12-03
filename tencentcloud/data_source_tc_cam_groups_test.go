package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamGroupsDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-group-ds-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamGroupsDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_groups.groups", "group_list.#"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_groups.groups", "group_list.0.name"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_groups.groups", "group_list.0.remark"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_groups.groups", "group_list.0.create_time"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_groups.groups", "group_list.0.group_id"),
				),
			},
		},
	})
}

func testAccCamGroupsDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_group" "test" {
  name   = "%s"
  remark = "group data source"
}

data "tencentcloudenterprise_cam_groups" "groups" {
  name = tencentcloudenterprise_cam_group.test.name
}
`, name)
}
