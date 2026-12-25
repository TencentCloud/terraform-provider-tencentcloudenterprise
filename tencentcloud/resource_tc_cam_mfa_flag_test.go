package tencentcloud

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccTencentCloudCamMfaFlag_basic(t *testing.T) {
	t.Parallel()

	userName := fmt.Sprintf("tf-mfauser-%s", acctest.RandString(6))

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCamMfaFlagConfig(userName, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamMfaFlagExists("tencentcloudenterprise_cam_mfa_flag.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "login_flag.0.phone", "0"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "action_flag.0.phone", "0"),
				),
			},
			{
				Config: testAccCamMfaFlagConfig(userName, 1, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamMfaFlagExists("tencentcloudenterprise_cam_mfa_flag.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "login_flag.0.phone", "1"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "action_flag.0.phone", "1"),
				),
			},
			{
				Config: testAccCamMfaFlagConfig(userName, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamMfaFlagExists("tencentcloudenterprise_cam_mfa_flag.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "login_flag.0.phone", "0"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_mfa_flag.test", "action_flag.0.phone", "0"),
				),
			},
		},
	})
}

func testAccCheckCamMfaFlagExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("[CHECK][CAM mfa_flag][Exists] resource %s not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("[CHECK][CAM mfa_flag][Exists] ID is not set")
		}
		uin, err := strconv.ParseUint(rs.Primary.ID, 10, 64)
		if err != nil {
			return err
		}
		camService := CamService{client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn}
		_, _, err = camService.DescribeCamMfaFlagById(context.Background(), uin)
		return err
	}
}

func testAccCamMfaFlagConfig(userName string, loginPhone, actionPhone int) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_user" "test" {
  name                = "%s"
  remark              = "cam mfa flag acc test"
  console_login       = false
  need_reset_password = false
  use_api             = false
  force_delete        = true
  phone_num           = "13800000003"
  country_code        = "86"
  email               = "%s@test.local"
}

resource "tencentcloudenterprise_cam_mfa_flag" "test" {
  op_uin = tonumber(tencentcloudenterprise_cam_user.test.uin)

  login_flag {
    phone  = %d
    stoken = 0
    token  = 0
    ukey   = 0
  }

  action_flag {
    phone  = %d
    stoken = 0
    token  = 0
    ukey   = 0
  }
}
`, userName, userName, loginPhone, actionPhone)
}
