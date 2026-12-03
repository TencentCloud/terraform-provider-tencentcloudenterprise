package tencentcloud

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccTencentCloudCamRolePolicyAttachmentByNameResource_basic(t *testing.T) {
	t.Parallel()
	rName := fmt.Sprintf("tf-rpa-%s", acctest.RandString(6))
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamRolePolicyAttachmentByNameDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamRolePolicyAttachmentByName_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamRolePolicyAttachmentByNameExists("tencentcloudenterprise_cam_role_policy_attachment_by_name.role_policy_attachment_basic"),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_cam_role_policy_attachment_by_name.role_policy_attachment_basic", "role_name"),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_cam_role_policy_attachment_by_name.role_policy_attachment_basic", "policy_name"),
				),
			},
			{
				ResourceName:      "tencentcloudenterprise_cam_role_policy_attachment_by_name.role_policy_attachment_basic",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckCamRolePolicyAttachmentByNameDestroy(s *terraform.State) error {
	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	camService := CamService{
		client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn,
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloudenterprise_cam_role_policy_attachment_by_name" {
			continue
		}
		items := strings.Split(rs.Primary.ID, "#")
		if len(items) < 2 {
			return fmt.Errorf("RolePolicyAttachmentId is invalid!")
		}
		roleName, policyName := items[0], items[1]
		params := make(map[string]interface{})
		params["policy_name"] = policyName
		instance, err := camService.DescribeRolePolicyAttachmentByName(ctx, roleName, params)

		if err == nil && instance != nil {
			return fmt.Errorf("[CHECK][CAM role policy attachment][Desctroy] check: CAM role policy attachment still exists: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckCamRolePolicyAttachmentByNameExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		logId := getLogId(contextNil)
		ctx := context.WithValue(context.TODO(), logIdKey, logId)

		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("[CHECK][CAM role policy attachment][Exist] check: CAM role policy attachment %s is not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("[CHECK][CAM role policy attachment][Exist] check: CAM role policy attachment id is not set")
		}
		camService := CamService{
			client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn,
		}
		items := strings.Split(rs.Primary.ID, "#")
		if len(items) < 2 {
			return fmt.Errorf("RolePolicyAttachmentId is invalid!")
		}
		roleName, policyName := items[0], items[1]
		params := make(map[string]interface{})
		params["policy_name"] = policyName
		instance, err := camService.DescribeRolePolicyAttachmentByName(ctx, roleName, params)

		if err != nil {
			return err
		}
		if instance == nil {
			return fmt.Errorf("[CHECK][CAM role policy attachment][Exist] check: CAM role policy attachment %s is not exist", rs.Primary.ID)
		}
		return nil
	}
}

// need to add policy resource definition
func testAccCamRolePolicyAttachmentByName_basic(name string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_role_by_name" "test" {
  name          = "%s"
  description   = "attachment by name"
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

resource "tencentcloudenterprise_cam_policy_by_name" "test" {
  name        = "%s-policy"
  description = "attachment by name"
  document    = jsonencode({
    version = "2.0"
    statement = [{
      effect   = "allow"
      action   = ["name/cvm:DescribeInstances"]
      resource = ["*"]
    }]
  })
}

resource "tencentcloudenterprise_cam_role_policy_attachment_by_name" "role_policy_attachment_basic" {
  role_name   = tencentcloudenterprise_cam_role_by_name.test.name
  policy_name = tencentcloudenterprise_cam_policy_by_name.test.name
}
`, name, name)
}
