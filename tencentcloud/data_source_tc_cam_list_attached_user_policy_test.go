package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamListAttachedUserPolicyDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-att-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamUserDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamListAttachedUserPolicyDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_list_attached_user_policy.foo", "id"),
				),
			},
		},
	})
}

func testAccCamListAttachedUserPolicyDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_user" "test" {
  name          = "%s"
  remark        = "attached policy data source"
  use_api       = false
  console_login = false
  force_delete  = true
}

data "tencentcloudenterprise_cam_list_attached_user_policy" "foo" {
  target_uin  = tencentcloudenterprise_cam_user.test.uin
  attach_type = 0
}
`, name)
}
