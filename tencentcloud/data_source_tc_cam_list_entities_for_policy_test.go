package tencentcloud

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccTencentCloudCamListEntitiesForPolicyDataSource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-ent-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamUserPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamListEntitiesForPolicyDataSourceBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_cam_list_entities_for_policy.foo", "list.0.uin"),
				),
			},
		},
	})
}

func testAccCamListEntitiesForPolicyDataSourceBasic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_user" "test" {
  name          = "%s"
  remark        = "entities data source"
  use_api       = false
  console_login = false
  force_delete  = true
}

resource "tencentcloudenterprise_cam_policy" "test" {
  name        = "%s"
  description = "entities data source"
  document    = jsonencode({
    version = "2.0"
    statement = [{
      effect   = "allow"
      action   = ["name/cvm:DescribeInstances"]
      resource = ["*"]
    }]
  })
}

resource "tencentcloudenterprise_cam_user_policy_attachment" "test" {
  user_id   = tencentcloudenterprise_cam_user.test.name
  policy_id = tencentcloudenterprise_cam_policy.test.id
}

data "tencentcloudenterprise_cam_list_entities_for_policy" "foo" {
  policy_id     = tonumber(tencentcloudenterprise_cam_policy.test.id)
  entity_filter = "User"

  depends_on = [tencentcloudenterprise_cam_user_policy_attachment.test]
}
`, name, name)
}
