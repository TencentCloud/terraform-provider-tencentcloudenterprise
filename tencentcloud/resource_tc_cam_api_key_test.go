package tencentcloud

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestCamListGroupsStringTotalNum(t *testing.T) {
	conn := testClient()
	conn.UseCamClient().WithHttpTransport(testTransport(func(r *http.Request) (*http.Response, error) {
		switch requestAction(r) {
		case "ListGroups":
			return testResponse(`{"Response":{"TotalNum":"1","GroupInfo":[{"GroupId":"42","GroupName":"sre-grp","Channel":"3","GroupType":"0","Remark":"ok"}],"RequestId":"req-lg"}}`), nil
		default:
			return nil, fmt.Errorf("unexpected action %s", requestAction(r))
		}
	}))

	svc := CamService{client: conn}
	group, err := svc.DescribeGroupById(context.Background(), "42")
	if err != nil {
		t.Fatalf("DescribeGroupById failed on string TotalNum: %v", err)
	}
	if group == nil || group.GroupId == nil || *group.GroupId != 42 || group.GroupName == nil || *group.GroupName != "sre-grp" {
		t.Fatalf("unexpected group: %#v", group)
	}

	groups, err := svc.DescribeGroupsByFilter(context.Background(), map[string]interface{}{"name": "sre-grp"})
	if err != nil {
		t.Fatalf("DescribeGroupsByFilter failed on string TotalNum: %v", err)
	}
	if len(groups) != 1 || *groups[0].GroupId != 42 {
		t.Fatalf("unexpected filtered groups: %#v", groups)
	}
}

func TestCamApiKeyDisableBeforeDelete(t *testing.T) {
	var actions []string
	conn := testClient()
	conn.UseCamClient().WithHttpTransport(testTransport(func(r *http.Request) (*http.Response, error) {
		action := requestAction(r)
		actions = append(actions, action)
		switch action {
		case "DisableApiKey":
			return testResponse(`{"Response":{"RequestId":"r1"}}`), nil
		case "DeleteApiKey":
			return testResponse(`{"Response":{"RequestId":"r2"}}`), nil
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	}))

	res := resourceTencentCloudCamApiKey()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"api_uin": "110000000160",
		"status":  camAPIKeyEnabled,
	})
	d.SetId("AKIDTEST123")

	if err := res.Delete(d, &TencentCloudClient{apiV3Conn: conn}); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(actions) != 2 || actions[0] != "DisableApiKey" || actions[1] != "DeleteApiKey" {
		t.Fatalf("expected [DisableApiKey DeleteApiKey], got %v", actions)
	}
}

func TestAccTencentCloudCamApiKey_basic(t *testing.T) {
	t.Parallel()

	userName := fmt.Sprintf("tf-keyuser-%s", acctest.RandString(6))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckCamApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCamApiKeyConfig(userName, camAPIKeyEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamApiKeyExists("tencentcloudenterprise_cam_api_key.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_api_key.test", "status", camAPIKeyEnabled),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_cam_api_key.test", "secret_id"),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_cam_api_key.test", "create_time"),
				),
			},
			{
				Config: testAccCamApiKeyConfig(userName, camAPIKeyDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamApiKeyExists("tencentcloudenterprise_cam_api_key.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_api_key.test", "status", camAPIKeyDisabled),
				),
			},
			{
				Config: testAccCamApiKeyConfig(userName, camAPIKeyEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCamApiKeyExists("tencentcloudenterprise_cam_api_key.test"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_cam_api_key.test", "status", camAPIKeyEnabled),
				),
			},
		},
	})
}

func testAccCheckCamApiKeyExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("[CHECK][CAM api_key][Exists] resource %s not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("[CHECK][CAM api_key][Exists] ID is not set")
		}
		apiUin, err := strconv.ParseUint(rs.Primary.Attributes["api_uin"], 10, 64)
		if err != nil {
			return err
		}
		camService := CamService{client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn}
		keys, err := camService.QueryApiKey(context.Background(), apiUin)
		if err != nil {
			return err
		}
		for _, k := range keys {
			if k.SecretId != nil && *k.SecretId == rs.Primary.ID {
				return nil
			}
		}
		return fmt.Errorf("[CHECK][CAM api_key][Exists] key %s not found for uin %d", rs.Primary.ID, apiUin)
	}
}

func testAccCheckCamApiKeyDestroy(s *terraform.State) error {
	camService := CamService{client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloudenterprise_cam_api_key" {
			continue
		}
		apiUin, err := strconv.ParseUint(rs.Primary.Attributes["api_uin"], 10, 64)
		if err != nil {
			continue
		}
		keys, err := camService.QueryApiKey(context.Background(), apiUin)
		if err != nil {
			continue
		}
		for _, k := range keys {
			if k.SecretId != nil && *k.SecretId == rs.Primary.ID {
				return fmt.Errorf("[CHECK][CAM api_key][Destroy] key still exists: %s", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccCamApiKeyConfig(userName, status string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_cam_user" "test" {
  name                = "%s"
  remark              = "cam api key acc test"
  console_login       = false
  need_reset_password = false
  use_api             = false
  force_delete        = true
  phone_num           = "13800000002"
  country_code        = "86"
  email               = "%s@test.local"
}

resource "tencentcloudenterprise_cam_api_key" "test" {
  api_uin = tencentcloudenterprise_cam_user.test.uin
  status  = "%s"
}
`, userName, userName, status)
}
