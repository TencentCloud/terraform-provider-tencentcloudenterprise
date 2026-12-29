package tencentcloud

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	cam20231005 "terraform-provider-tencentcloudenterprise/sdk/cam/v20231005"
	common2 "terraform-provider-tencentcloudenterprise/sdk/common"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var (
	testAccOcloudProvider  *schema.Provider
	testAccOcloudProviders map[string]*schema.Provider
)

func init() {
	testAccOcloudProvider = Provider()
	testAccOcloudProviders = map[string]*schema.Provider{
		"tencentcloudenterprise": testAccOcloudProvider,
	}
}

func testAccOcloudTenantPreCheck(t *testing.T) {
	if os.Getenv(PROVIDER_SECRET_ID) == "" || os.Getenv(PROVIDER_SECRET_KEY) == "" || os.Getenv(PROVIDER_DOMAIN) == "" {
		t.Fatalf("%s, %s, and %s must be set for tenant acceptance tests", PROVIDER_SECRET_ID, PROVIDER_SECRET_KEY, PROVIDER_DOMAIN)
	}
	if os.Getenv(PROVIDER_REGION) == "" {
		t.Fatalf("%s must be set for tenant acceptance tests", PROVIDER_REGION)
	}
}

func testAccOcloudPreCheck(t *testing.T) {
	hasOcloudBlock := os.Getenv(PROVIDER_OCLOUD_SECRET_ID) != "" &&
		os.Getenv(PROVIDER_OCLOUD_SECRET_KEY) != "" &&
		os.Getenv(PROVIDER_OCLOUD_DOMAIN) != ""
	topDomain := strings.ToLower(strings.TrimSpace(os.Getenv(PROVIDER_DOMAIN)))
	hasSinglePlane := os.Getenv(PROVIDER_SECRET_ID) != "" &&
		os.Getenv(PROVIDER_SECRET_KEY) != "" &&
		topDomain != "" && !strings.HasPrefix(topDomain, "api3.")
	if !hasOcloudBlock && !hasSinglePlane {
		t.Skip("skipping Ocloud acceptance test: configure TENCENTCLOUD_OCLOUD_* or single-plane TENCENTCLOUD_DOMAIN=yunapi3.*")
	}
	if os.Getenv(PROVIDER_REGION) == "" && os.Getenv(PROVIDER_OCLOUD_REGION) == "" {
		t.Fatalf("%s or %s must be set for Ocloud acceptance tests", PROVIDER_REGION, PROVIDER_OCLOUD_REGION)
	}
}

func testAccOcloudSuffix() string {
	return fmt.Sprintf("%d", time.Now().Unix()%100000)
}

func TestAccTencentCloudOcloudCam_basic(t *testing.T) {
	suffix := testAccOcloudSuffix()
	userName := "tf_acc_oc_u_" + suffix
	groupName := "tf_acc_oc_g_" + suffix
	policyName := "tf_acc_oc_p_" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCamDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCamConfig(userName, groupName, policyName, "acc group remark v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_user.test", "name", userName),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_ocloud_cam_user.test", "uid"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_group.test", "name", groupName),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_group.test", "remark", "acc group remark v1"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_policy.test", "name", policyName),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cam_users.test", "user_list.#", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cam_groups.test", "group_list.#", "1"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cam_policies.cvm_full", "policy_list.0.policy_id"),
				),
			},
			{
				// Resource-only step before ImportStateVerify (SDKv2 checks all state entries incl. data sources).
				Config: testAccOcloudCamResourceOnlyConfig(userName, groupName, policyName, "acc group remark v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_group.test", "remark", "acc group remark v2"),
				),
			},
			{
				ResourceName:      "tencentcloudenterprise_ocloud_cam_group.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckOcloudCamDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	service := CamService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cam_user":
			user, err := service.DescribeUserById(ctx, rs.Primary.ID)
			if err != nil {
				if isExpectError(err, []string{"ResourceNotFound", "InvalidParameter.UserNotExist"}) {
					continue
				}
				return err
			}
			if user != nil {
				return fmt.Errorf("ocloud CAM user %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cam_group":
			group, err := service.DescribeGroupById(ctx, rs.Primary.ID)
			if err != nil {
				if isExpectError(err, []string{"ResourceNotFound", "InvalidParameter.GroupNotExist"}) {
					continue
				}
				return err
			}
			if group != nil {
				return fmt.Errorf("ocloud CAM group %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cam_policy":
			policy, err := service.DescribePolicyById(ctx, rs.Primary.ID)
			if err != nil {
				if isExpectError(err, []string{"ResourceNotFound", "InvalidParameter.PolicyIdNotExist", "OperationDenied"}) {
					continue
				}
				return err
			}
			if policy != nil && policy.Response != nil && policy.Response.PolicyName != nil && *policy.Response.PolicyName != "" {
				return fmt.Errorf("ocloud CAM policy %s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccOcloudCamConfig(userName, groupName, policyName, remark string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cam_user" "test" {
  name                = %q
  remark              = "tf acc ocloud user"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138000"
  country_code        = "86"
  email               = "%s@example.com"
  force_delete        = true
}

resource "tencentcloudenterprise_ocloud_cam_group" "test" {
  name   = %q
  remark = %q
}

resource "tencentcloudenterprise_ocloud_cam_group_membership" "test" {
  group_id   = tencentcloudenterprise_ocloud_cam_group.test.id
  user_names = [tencentcloudenterprise_ocloud_cam_user.test.name]
}

resource "tencentcloudenterprise_ocloud_cam_policy" "test" {
  name        = %q
  description = "tf acc ocloud CVM/CBS policy"
  document = jsonencode({
    version = "2.0"
    statement = [
      {
        action = [
          "cvm:*",
          "cbs:DescribeDisks",
        ]
        resource = ["*"]
        effect   = "allow"
      }
    ]
  })
}

data "tencentcloudenterprise_ocloud_cam_policies" "cvm_full" {
  name = "CVMFullAccess"
  type = 2
}

resource "tencentcloudenterprise_ocloud_cam_user_policy_attachment" "custom" {
  user_id   = tencentcloudenterprise_ocloud_cam_user.test.id
  policy_id = tencentcloudenterprise_ocloud_cam_policy.test.id
}

resource "tencentcloudenterprise_ocloud_cam_user_policy_attachment" "preset" {
  user_id   = tencentcloudenterprise_ocloud_cam_user.test.id
  policy_id = data.tencentcloudenterprise_ocloud_cam_policies.cvm_full.policy_list[0].policy_id
}

resource "tencentcloudenterprise_ocloud_cam_group_policy_attachment" "group" {
  group_id  = tencentcloudenterprise_ocloud_cam_group.test.id
  policy_id = tencentcloudenterprise_ocloud_cam_policy.test.id
}

data "tencentcloudenterprise_ocloud_cam_users" "test" {
  name       = tencentcloudenterprise_ocloud_cam_user.test.name
  depends_on = [tencentcloudenterprise_ocloud_cam_user.test]
}

data "tencentcloudenterprise_ocloud_cam_groups" "test" {
  name       = tencentcloudenterprise_ocloud_cam_group.test.name
  depends_on = [tencentcloudenterprise_ocloud_cam_group.test]
}
`, userName, userName, groupName, remark, policyName)
}

func testAccOcloudCamResourceOnlyConfig(userName, groupName, policyName, remark string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cam_user" "test" {
  name                = %q
  remark              = "tf acc ocloud user"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138000"
  country_code        = "86"
  email               = "%s@example.com"
  force_delete        = true
}

resource "tencentcloudenterprise_ocloud_cam_group" "test" {
  name   = %q
  remark = %q
}

resource "tencentcloudenterprise_ocloud_cam_group_membership" "test" {
  group_id   = tencentcloudenterprise_ocloud_cam_group.test.id
  user_names = [tencentcloudenterprise_ocloud_cam_user.test.name]
}

resource "tencentcloudenterprise_ocloud_cam_policy" "test" {
  name        = %q
  description = "tf acc ocloud CVM/CBS policy"
  document = jsonencode({
    version = "2.0"
    statement = [
      {
        action = [
          "cvm:*",
          "cbs:DescribeDisks",
        ]
        resource = ["*"]
        effect   = "allow"
      }
    ]
  })
}

resource "tencentcloudenterprise_ocloud_cam_user_policy_attachment" "custom" {
  user_id   = tencentcloudenterprise_ocloud_cam_user.test.id
  policy_id = tencentcloudenterprise_ocloud_cam_policy.test.id
}

resource "tencentcloudenterprise_ocloud_cam_group_policy_attachment" "group" {
  group_id  = tencentcloudenterprise_ocloud_cam_group.test.id
  policy_id = tencentcloudenterprise_ocloud_cam_policy.test.id
}
`, userName, userName, groupName, remark, policyName)
}

func TestAccTencentCloudOcloudCwhistle_basic(t *testing.T) {
	suffix := testAccOcloudSuffix()
	userName := "tf_acc_cw_u_" + suffix
	rgName := "tf-acc-oc-rg-" + suffix
	tmplName := "tf-acc-oc-ntpl-" + suffix
	routeName := "tf-acc-oc-rt-" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCwhistleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCwhistleConfig(userName, rgName, tmplName, routeName, "acc cwhistle v1", "1h"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_rule_group.test", "name", rgName),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_rule_group.test", "comment", "acc cwhistle v1"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_notice_content_template.test", "name", tmplName),
					resource.TestCheckResourceAttrPair(
						"tencentcloudenterprise_ocloud_cwhistle_route.test", "content_tmpl_id",
						"tencentcloudenterprise_ocloud_cwhistle_notice_content_template.test", "id",
					),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_route.test", "repeat_interval", "1h"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cwhistle_routes.test", "total_count", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cwhistle_rule_groups.test", "total_count", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cwhistle_notice_content_templates.test", "total_count", "1"),
				),
			},
			{
				Config: testAccOcloudCwhistleConfig(userName, rgName, tmplName, routeName, "acc cwhistle v2", "2h"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_rule_group.test", "comment", "acc cwhistle v2"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_route.test", "repeat_interval", "2h"),
				),
			},
		},
	})
}

func testAccCheckOcloudCwhistleDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	service := InfrastoreService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cwhistle_rule_group":
			rg, err := service.DescribeRuleGroupById(ctx, rs.Primary.ID)
			if err != nil {
				continue
			}
			if rg != nil {
				return fmt.Errorf("ocloud CWhistle rule group %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cwhistle_notice_content_template":
			tmpl, err := service.DescribeNoticeContentTmplById(ctx, rs.Primary.ID)
			if err != nil {
				continue
			}
			if tmpl != nil {
				return fmt.Errorf("ocloud CWhistle notice content template %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cwhistle_route":
			route, err := service.DescribeRouteById(ctx, rs.Primary.ID)
			if err != nil {
				continue
			}
			if route != nil {
				return fmt.Errorf("ocloud CWhistle route %s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccOcloudCwhistleConfig(userName, rgName, tmplName, routeName, comment, repeatInterval string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cam_user" "cwhistle_receiver" {
  name                = %q
  remark              = "tf acc cwhistle receiver"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138001"
  country_code        = "86"
  email               = "%s@example.com"
  force_delete        = true
}

resource "tencentcloudenterprise_ocloud_cwhistle_rule_group" "test" {
  name     = %q
  product  = "cvm"
  interval = "1m"
  enable   = "true"
  type     = "alert"
  comment  = %q

  labels {
    name  = "rule_type"
    value = "alert"
  }

  labels {
    name  = "tcs_product"
    value = "cvm"
  }

  labels {
    name  = "tcs_type"
    value = "cvm_device"
  }

  rules {
    name     = "硬盘IO等待时间越限告警"
    type     = "alert"
    for      = "1m"
    expr     = "barad_disk_await{tcs_product=\"cvm\", tcs_type=\"cvm_device\"} > 50"
    severity = "critical"
    desc     = "tf acc cwhistle rule"

    labels {
      name  = "alert_severity"
      value = "3"
    }

    labels {
      name  = "tcs_product"
      value = "cvm"
    }

    labels {
      name  = "tcs_type"
      value = "cvm_device"
    }
  }
}

resource "tencentcloudenterprise_ocloud_cwhistle_notice_content_template" "test" {
  name            = %q
  matching_source = "MT_PROME"

  notice_contents {
    matching_channel = "email"

    content_templates {
      matching_status = "firing"
      title           = base64encode("[ACC Firing] {{ .AlertRule }}")
      content         = base64encode("Firing: {{ .AlertObject }}")
    }

    content_templates {
      matching_status = "resolved"
      title           = base64encode("[ACC Resolved] {{ .AlertRule }}")
      content         = base64encode("Resolved: {{ .AlertObject }}")
    }
  }
}

resource "tencentcloudenterprise_ocloud_cwhistle_route" "test" {
  name            = %q
  products        = ["cvm"]
  flag            = 2
  send_firing     = true
  send_resolved   = true
  repeat_interval = %q
  content_tmpl_id = tencentcloudenterprise_ocloud_cwhistle_notice_content_template.test.id

  strategies {
    id   = tencentcloudenterprise_ocloud_cwhistle_rule_group.test.rule_group_id
    name = tencentcloudenterprise_ocloud_cwhistle_rule_group.test.name
  }

  channels {
    name  = "email"
    value = "true"
  }

  users {
    name  = "${tencentcloudenterprise_ocloud_cam_user.cwhistle_receiver.name}|${tencentcloudenterprise_ocloud_cam_user.cwhistle_receiver.name}"
    value = tostring(tencentcloudenterprise_ocloud_cam_user.cwhistle_receiver.uid)
  }
}

data "tencentcloudenterprise_ocloud_cwhistle_rule_groups" "test" {
  name       = tencentcloudenterprise_ocloud_cwhistle_rule_group.test.name
  depends_on = [tencentcloudenterprise_ocloud_cwhistle_rule_group.test]
}

data "tencentcloudenterprise_ocloud_cwhistle_notice_content_templates" "test" {
  name       = tencentcloudenterprise_ocloud_cwhistle_notice_content_template.test.name
  depends_on = [tencentcloudenterprise_ocloud_cwhistle_notice_content_template.test]
}

data "tencentcloudenterprise_ocloud_cwhistle_routes" "test" {
  name       = tencentcloudenterprise_ocloud_cwhistle_route.test.name
  depends_on = [tencentcloudenterprise_ocloud_cwhistle_route.test]
}
`, userName, userName, rgName, comment, tmplName, routeName, repeatInterval)
}

func TestAccTencentCloudOcloudCbs_basic(t *testing.T) {
	suffix := testAccOcloudSuffix()
	zone := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_CBS_ZONE"))
	if zone == "" {
		t.Skip("skipping: set TENCENTCLOUD_OCLOUD_CBS_ZONE to run Ocloud CBS acceptance test")
	}
	diskName1 := "tf-acc-oc-cbs-" + suffix
	diskName2 := diskName1 + "-v2"
	snapName := "tf-acc-oc-snap-" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCbsDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCbsConfig(zone, diskName1, 50, snapName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "availability_zone", zone),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "storage_type", "CLOUD_PREMIUM"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "storage_size", "50"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "storage_name", diskName1),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_snapshot.test", "snapshot_status", "NORMAL"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cbs_storages.test", "storage_list.#", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cbs_snapshots.test", "snapshot_list.#", "1"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cbs_storage_pool_groups.test", "total_count"),
				),
			},
			{
				// Simultaneous resize (50 -> 60 GB) and rename verifies resize-before-rename ordering fix.
				// Resource-only config before ImportStateVerify step.
				Config: testAccOcloudCbsResourceOnlyConfig(zone, diskName2, 60),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "storage_size", "60"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cbs_storage.test", "storage_name", diskName2),
				),
			},
			{
				ResourceName:            "tencentcloudenterprise_ocloud_cbs_storage.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"internal_direct_create"},
			},
		},
	})
}

func testAccCheckOcloudCbsDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	service := OcloudCbsService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cbs_storage":
			disk, err := service.DescribeDiskById(ctx, rs.Primary.ID)
			if err != nil {
				return err
			}
			if disk != nil {
				return fmt.Errorf("ocloud CBS disk %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cbs_snapshot":
			snap, err := service.DescribeSnapshotById(ctx, rs.Primary.ID)
			if err != nil {
				return err
			}
			if snap != nil {
				return fmt.Errorf("ocloud CBS snapshot %s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccOcloudCbsConfig(zone, diskName string, size int, snapName string) string {
	return fmt.Sprintf(`
data "tencentcloudenterprise_ocloud_cbs_storage_pool_groups" "test" {
  limit = 10
}

resource "tencentcloudenterprise_ocloud_cbs_storage" "test" {
  availability_zone = %q
  storage_type      = "CLOUD_PREMIUM"
  storage_size      = %d
  storage_name      = %q
  charge_type       = "POSTPAID_BY_HOUR"
}

resource "tencentcloudenterprise_ocloud_cbs_snapshot" "test" {
  storage_id    = tencentcloudenterprise_ocloud_cbs_storage.test.id
  snapshot_name = %q
  depends_on    = [tencentcloudenterprise_ocloud_cbs_storage.test]
}

data "tencentcloudenterprise_ocloud_cbs_storages" "test" {
  storage_id = tencentcloudenterprise_ocloud_cbs_storage.test.id
  depends_on = [tencentcloudenterprise_ocloud_cbs_storage.test]
}

data "tencentcloudenterprise_ocloud_cbs_snapshots" "test" {
  snapshot_id = tencentcloudenterprise_ocloud_cbs_snapshot.test.id
  depends_on  = [tencentcloudenterprise_ocloud_cbs_snapshot.test]
}
`, zone, size, diskName, snapName)
}

func testAccOcloudCbsResourceOnlyConfig(zone, diskName string, size int) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cbs_storage" "test" {
  availability_zone = %q
  storage_type      = "CLOUD_PREMIUM"
  storage_size      = %d
  storage_name      = %q
  charge_type       = "POSTPAID_BY_HOUR"
}
`, zone, size, diskName)
}

func testAccOcloudPickHealthyClassicHost(t *testing.T, zoneId string) string {
	if v := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_CVM_HOST_IP")); v != "" {
		return v
	}
	sid := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_SECRET_ID))
	skey := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_SECRET_KEY))
	dom := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_DOMAIN))
	reg := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_REGION))
	proto := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_PROTOCOL))
	tok := strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_SECURITY_TOKEN))
	if sid == "" || skey == "" || dom == "" {
		sid = strings.TrimSpace(os.Getenv(PROVIDER_SECRET_ID))
		skey = strings.TrimSpace(os.Getenv(PROVIDER_SECRET_KEY))
		dom = strings.TrimSpace(os.Getenv(PROVIDER_DOMAIN))
		tok = strings.TrimSpace(os.Getenv(PROVIDER_SECURITY_TOKEN))
	}
	if reg == "" {
		reg = strings.TrimSpace(os.Getenv(PROVIDER_REGION))
	}
	if proto == "" {
		proto = strings.TrimSpace(os.Getenv(PROVIDER_PROTOCOL))
	}
	if proto == "" {
		proto = "HTTP"
	}
	conn := &connectivity.TencentCloudClient{
		CredentialTce: common2.NewTokenCredential(sid, skey, tok),
		Region:        reg,
		Protocol:      proto,
		Domain:        dom,
	}
	svc := OcloudCvmService{client: conn}
	hosts, err := svc.DescribeHostsByFilter(context.Background(), zoneId, "CLASSIC", "", "")
	if err != nil {
		t.Skipf("env_issue: failed to list CLASSIC hosts to pick a healthy target: %v", err)
	}
	for _, h := range hosts {
		if h == nil || h.HostIp == nil || h.HostResource == nil {
			continue
		}
		if h.HostState == nil || *h.HostState != "ONLINE" ||
			h.HostStatus == nil || *h.HostStatus != "NORMAL" ||
			h.Pool == nil || *h.Pool != "qcloud" {
			continue
		}
		if h.HostResource.CpuAvailable != nil && *h.HostResource.CpuAvailable >= 100 &&
			h.HostResource.MemoryAvailable != nil && *h.HostResource.MemoryAvailable >= 1024 {
			return *h.HostIp
		}
	}
	t.Skipf("env_issue: no healthy pool=qcloud CLASSIC host with >=1024MB free memory in zone %s (set TENCENTCLOUD_OCLOUD_CVM_HOST_IP to override)", zoneId)
	return ""
}

func TestAccTencentCloudOcloudCvmAndAttachment_basic(t *testing.T) {
	testAccOcloudPreCheck(t)
	suffix := testAccOcloudSuffix()
	zoneId := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_CVM_ZONE_ID"))
	imageUuid := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_CVM_IMAGE_UUID"))
	cbsZone := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_CBS_ZONE"))
	if zoneId == "" || imageUuid == "" || cbsZone == "" {
		t.Skip("skipping: set TENCENTCLOUD_OCLOUD_CVM_ZONE_ID, TENCENTCLOUD_OCLOUD_CVM_IMAGE_UUID, and TENCENTCLOUD_OCLOUD_CBS_ZONE to run Ocloud CVM + CBS attachment acceptance test")
	}
	hostIp := testAccOcloudPickHealthyClassicHost(t, zoneId)
	cvmName1 := "tf-acc-oc-cvm-" + suffix
	cvmName2 := cvmName1 + "-v2"
	diskName := "tf-acc-oc-att-" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCvmAndCbsDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCvmAndAttachmentConfig(zoneId, imageUuid, hostIp, cbsZone, cvmName1, diskName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cvm_instance.test", "instance_name", cvmName1),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cvm_instance.test", "cpu", "1"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cvm_instance.test", "memory", "1024"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cvm_instance.test", "status", "3"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cvm_instances.test", "instance_list.#", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cbs_storages.test", "storage_list.0.attached", "true"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cvm_images.test", "image_list.0.image_uuid"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cvm_hosts.test", "host_list.0.host_ip"),
				),
			},
			{
				// Resource-only config before ImportStateVerify step.
				Config: testAccOcloudCvmAndAttachmentResourceOnlyConfig(zoneId, imageUuid, hostIp, cbsZone, cvmName2, diskName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cvm_instance.test", "instance_name", cvmName2),
				),
			},
			{
				ResourceName:            "tencentcloudenterprise_ocloud_cvm_instance.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "host_ips", "project_id", "username"},
			},
		},
	})
}

func testAccCheckOcloudCvmAndCbsDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	cvmSvc := OcloudCvmService{client: conn}
	cbsSvc := OcloudCbsService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cvm_instance":
			inst, err := cvmSvc.DescribeInstanceById(ctx, rs.Primary.ID)
			if err != nil {
				return err
			}
			if inst != nil {
				return fmt.Errorf("ocloud CVM instance %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cbs_storage":
			disk, err := cbsSvc.DescribeDiskById(ctx, rs.Primary.ID)
			if err != nil {
				return err
			}
			if disk != nil {
				return fmt.Errorf("ocloud CBS disk %s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccOcloudCvmAndAttachmentConfig(zoneId, imageUuid, hostIp, cbsZone, cvmName, diskName string) string {
	return fmt.Sprintf(`
data "tencentcloudenterprise_ocloud_cvm_images" "test" {
  resource_type = "O_CLOUD_RESOURCE"
}

data "tencentcloudenterprise_ocloud_cvm_hosts" "test" {
  zone_id     = %q
  net_version = "CLASSIC"
}

resource "tencentcloudenterprise_ocloud_cvm_instance" "test" {
  zone_id          = %q
  image_uuid       = %q
  cpu              = 1
  memory           = 1024
  instance_name    = %q
  system_disk_type = "cbsPremium"
  system_disk_size = 50
  host_ips         = [%q]
  running_flag     = true
  force_delete     = true
}

resource "tencentcloudenterprise_ocloud_cbs_storage" "test" {
  availability_zone = %q
  storage_type      = "CLOUD_PREMIUM"
  storage_size      = 50
  storage_name      = %q
  charge_type       = "POSTPAID_BY_HOUR"
}

resource "tencentcloudenterprise_ocloud_cbs_storage_attachment" "test" {
  storage_id    = tencentcloudenterprise_ocloud_cbs_storage.test.id
  instance_id   = tencentcloudenterprise_ocloud_cvm_instance.test.id
  instance_type = "RAW_CVM"
}

data "tencentcloudenterprise_ocloud_cvm_instances" "test" {
  instance_id = tencentcloudenterprise_ocloud_cvm_instance.test.id
  depends_on  = [tencentcloudenterprise_ocloud_cvm_instance.test]
}

data "tencentcloudenterprise_ocloud_cbs_storages" "test" {
  storage_id = tencentcloudenterprise_ocloud_cbs_storage.test.id
  depends_on = [tencentcloudenterprise_ocloud_cbs_storage_attachment.test]
}
`, zoneId, zoneId, imageUuid, cvmName, hostIp, cbsZone, diskName)
}

func testAccOcloudCvmAndAttachmentResourceOnlyConfig(zoneId, imageUuid, hostIp, cbsZone, cvmName, diskName string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cvm_instance" "test" {
  zone_id          = %q
  image_uuid       = %q
  cpu              = 1
  memory           = 1024
  instance_name    = %q
  system_disk_type = "cbsPremium"
  system_disk_size = 50
  host_ips         = [%q]
  running_flag     = true
  force_delete     = true
}

resource "tencentcloudenterprise_ocloud_cbs_storage" "test" {
  availability_zone = %q
  storage_type      = "CLOUD_PREMIUM"
  storage_size      = 50
  storage_name      = %q
  charge_type       = "POSTPAID_BY_HOUR"
}

resource "tencentcloudenterprise_ocloud_cbs_storage_attachment" "test" {
  storage_id    = tencentcloudenterprise_ocloud_cbs_storage.test.id
  instance_id   = tencentcloudenterprise_ocloud_cvm_instance.test.id
  instance_type = "RAW_CVM"
}
`, zoneId, imageUuid, cvmName, hostIp, cbsZone, diskName)
}

func TestAccTencentCloudOcloudDualPlane_basic(t *testing.T) {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(os.Getenv(PROVIDER_DOMAIN))), "api3.") ||
		!strings.HasPrefix(strings.ToLower(strings.TrimSpace(os.Getenv(PROVIDER_OCLOUD_DOMAIN))), "yunapi3.") {
		t.Skip("skipping dual-plane acceptance test: requires both TENCENTCLOUD_DOMAIN=api3.* and TENCENTCLOUD_OCLOUD_DOMAIN=yunapi3.*")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccOcloudTenantPreCheck(t); testAccOcloudPreCheck(t) },
		Providers: testAccOcloudProviders,
		Steps: []resource.TestStep{
			{
				Config: `
data "tencentcloudenterprise_availability_zones" "tenant" {}
data "tencentcloudenterprise_ocloud_cwhistle_routes" "ops" {}
data "tencentcloudenterprise_ocloud_cvm_images" "ops" {
  resource_type = "O_CLOUD_RESOURCE"
}
data "tencentcloudenterprise_ocloud_cbs_storage_pool_groups" "ops" {
  limit = 10
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_availability_zones.tenant", "zones.0.name"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cwhistle_routes.ops", "total_count"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cvm_images.ops", "image_list.0.image_uuid"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_ocloud_cbs_storage_pool_groups.ops", "total_count"),
				),
			},
		},
	})
}

func TestAccTencentCloudOcloudCamUserProductMenus_basic(t *testing.T) {
	menu1 := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_MENU_UUID_1"))
	menu2 := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_MENU_UUID_2"))
	if menu1 == "" || menu2 == "" {
		t.Skip("skipping: set TENCENTCLOUD_OCLOUD_MENU_UUID_1 and TENCENTCLOUD_OCLOUD_MENU_UUID_2 to run Ocloud CAM user product menus acceptance test")
	}
	product1 := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_MENU_PRODUCT_1"))
	if product1 == "" {
		product1 = "vmm"
	}
	product2 := strings.TrimSpace(os.Getenv("TENCENTCLOUD_OCLOUD_MENU_PRODUCT_2"))
	if product2 == "" {
		product2 = "hcbs"
	}
	suffix := testAccOcloudSuffix()
	userName := "tf_acc_pm_u_" + suffix

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCamUserProductMenusDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCamUserProductMenusConfigV1(userName, product1, menu1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"tencentcloudenterprise_ocloud_cam_user_product_menus.test", "target_user_uin",
						"tencentcloudenterprise_ocloud_cam_user.test", "uin",
					),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_user_product_menus.test", "product_menus.#", "1"),
				),
			},
			{
				Config: testAccOcloudCamUserProductMenusConfigV2(userName, product1, menu1, product2, menu2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cam_user_product_menus.test", "product_menus.#", "2"),
				),
			},
			{
				ResourceName:            "tencentcloudenterprise_ocloud_cam_user_product_menus.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"product_menus", "target_user_name"},
			},
		},
	})
}

func testAccCheckOcloudCamUserProductMenusDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	camService := CamService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cam_user":
			user, err := camService.DescribeUserById(ctx, rs.Primary.ID)
			if err != nil {
				if isExpectError(err, []string{"ResourceNotFound", "InvalidParameter.UserNotExist"}) {
					continue
				}
				return err
			}
			if user != nil {
				return fmt.Errorf("ocloud CAM user %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cam_user_product_menus":
			uin, err := strconv.ParseUint(rs.Primary.ID, 10, 64)
			if err != nil {
				continue
			}
			req := cam20231005.NewDescribeUserProductMenusRequest()
			req.TargetUserUin = helper.Uint64(uin)
			resp, err := conn.UseCam20231005Client().DescribeUserProductMenus(req)
			if err != nil {
				if isInfrastoreNotFound(err) || isExpectError(err, []string{"ResourceNotFound", "InvalidParameter.UserNotExist"}) {
					continue
				}
				return err
			}
			if resp != nil && resp.Response != nil && len(resp.Response.DataList) > 0 {
				return fmt.Errorf("ocloud CAM user product menus for %s still exist after destroy: %v", rs.Primary.ID, len(resp.Response.DataList))
			}
		}
	}
	return nil
}

func testAccOcloudCamUserProductMenusConfigV1(userName, product1, menu1 string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cam_user" "test" {
  name                = %q
  remark              = "tf acc ocloud product menus user"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138002"
  country_code        = "86"
  email               = "%s@example.com"
  force_delete        = true
}

resource "tencentcloudenterprise_ocloud_cam_user_product_menus" "test" {
  target_user_uin  = tencentcloudenterprise_ocloud_cam_user.test.uin
  target_user_name = tencentcloudenterprise_ocloud_cam_user.test.name

  product_menus {
    product_name = %q
    uuid         = %q
  }
}
`, userName, userName, product1, menu1)
}

func testAccOcloudCamUserProductMenusConfigV2(userName, product1, menu1, product2, menu2 string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cam_user" "test" {
  name                = %q
  remark              = "tf acc ocloud product menus user"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138002"
  country_code        = "86"
  email               = "%s@example.com"
  force_delete        = true
}

resource "tencentcloudenterprise_ocloud_cam_user_product_menus" "test" {
  target_user_uin  = tencentcloudenterprise_ocloud_cam_user.test.uin
  target_user_name = tencentcloudenterprise_ocloud_cam_user.test.name

  product_menus {
    product_name = %q
    uuid         = %q
  }

  product_menus {
    product_name = %q
    uuid         = %q
  }
}
`, userName, userName, product1, menu1, product2, menu2)
}

func TestAccTencentCloudOcloudCwhistleExtended_basic(t *testing.T) {
	suffix := testAccOcloudSuffix()
	silenceName := "tf-acc-oc-sil-" + suffix
	tplName := "tf-acc-oc-tpl-" + suffix
	startsAt := time.Now().UTC().Add(1 * time.Hour).Format(time.RFC3339)
	endsAt := time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccOcloudPreCheck(t) },
		Providers:    testAccOcloudProviders,
		CheckDestroy: testAccCheckOcloudCwhistleExtendedDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOcloudCwhistleExtendedConfig(silenceName, tplName, startsAt, endsAt, "acc silence v1", "1m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_silence.test", "name", silenceName),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_silence.test", "comment", "acc silence v1"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_template.test", "name", tplName),
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_template.test", "product", "cvm"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cwhistle_silences.test", "total_count", "1"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_ocloud_cwhistle_templates.test", "total_count", "1"),
				),
			},
			{
				// Resource-only config before ImportStateVerify step.
				Config: testAccOcloudCwhistleExtendedResourceOnlyConfig(silenceName, tplName, startsAt, endsAt, "acc silence v2", "2m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("tencentcloudenterprise_ocloud_cwhistle_silence.test", "comment", "acc silence v2"),
				),
			},
			{
				ResourceName:      "tencentcloudenterprise_ocloud_cwhistle_silence.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckOcloudCwhistleExtendedDestroy(s *terraform.State) error {
	conn := testAccOcloudProvider.Meta().(*TencentCloudClient).OcloudConn()
	service := InfrastoreService{client: conn}
	ctx := context.Background()

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "tencentcloudenterprise_ocloud_cwhistle_silence":
			sil, err := service.DescribeSilenceById(ctx, rs.Primary.ID)
			if err != nil {
				continue
			}
			if sil != nil {
				return fmt.Errorf("ocloud CWhistle silence %s still exists after destroy", rs.Primary.ID)
			}
		case "tencentcloudenterprise_ocloud_cwhistle_template":
			tpl, err := service.DescribeInfraTemplateById(ctx, rs.Primary.ID)
			if err != nil {
				continue
			}
			if tpl != nil {
				return fmt.Errorf("ocloud CWhistle template %s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccOcloudCwhistleExtendedConfig(silenceName, tplName, startsAt, endsAt, silComment, tplInterval string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cwhistle_silence" "test" {
  name      = %q
  product   = "cvm"
  starts_at = %q
  ends_at   = %q
  comment   = %q

  objects {
    type  = 0
    name  = "tcs_product"
    value = "cvm"
  }
}

resource "tencentcloudenterprise_ocloud_cwhistle_template" "test" {
  name          = %q
  product       = "cvm"
  module        = "cvm_device"
  biz_type      = "metric"
  template_type = "metric_rule_group"
  source_type   = "custom"
  content = jsonencode({
    Name     = %q
    Interval = %q
    Labels = [
      { Name = "rule_type", Value = "alert" },
      { Name = "tcs_product", Value = "cvm" },
      { Name = "tcs_type", Value = "cvm_device" },
    ]
    Rules = [
      {
        Name     = "tf_acc_tpl_rule"
        Type     = "alert"
        For  = "1m"
        Expr = "barad_disk_await{tcs_product=\"cvm\", tcs_type=\"cvm_device\"} > 50"
        Labels = [
          { Name = "alert_severity", Value = "3" },
          { Name = "tcs_product", Value = "cvm" },
          { Name = "tcs_type", Value = "cvm_device" },
        ]
      }
    ]
  })
}

data "tencentcloudenterprise_ocloud_cwhistle_silences" "test" {
  name       = tencentcloudenterprise_ocloud_cwhistle_silence.test.name
  depends_on = [tencentcloudenterprise_ocloud_cwhistle_silence.test]
}

data "tencentcloudenterprise_ocloud_cwhistle_templates" "test" {
  name       = tencentcloudenterprise_ocloud_cwhistle_template.test.name
  depends_on = [tencentcloudenterprise_ocloud_cwhistle_template.test]
}
`, silenceName, startsAt, endsAt, silComment, tplName, tplName, tplInterval)
}

func testAccOcloudCwhistleExtendedResourceOnlyConfig(silenceName, tplName, startsAt, endsAt, silComment, tplInterval string) string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_ocloud_cwhistle_silence" "test" {
  name      = %q
  product   = "cvm"
  starts_at = %q
  ends_at   = %q
  comment   = %q

  objects {
    type  = 0
    name  = "tcs_product"
    value = "cvm"
  }
}

resource "tencentcloudenterprise_ocloud_cwhistle_template" "test" {
  name          = %q
  product       = "cvm"
  module        = "cvm_device"
  biz_type      = "metric"
  template_type = "metric_rule_group"
  source_type   = "custom"
  content = jsonencode({
    Name     = %q
    Interval = %q
    Labels = [
      { Name = "rule_type", Value = "alert" },
      { Name = "tcs_product", Value = "cvm" },
      { Name = "tcs_type", Value = "cvm_device" },
    ]
    Rules = [
      {
        Name     = "tf_acc_tpl_rule"
        Type     = "alert"
        For  = "1m"
        Expr = "barad_disk_await{tcs_product=\"cvm\", tcs_type=\"cvm_device\"} > 50"
        Labels = [
          { Name = "alert_severity", Value = "3" },
          { Name = "tcs_product", Value = "cvm" },
          { Name = "tcs_type", Value = "cvm_device" },
        ]
      }
    ]
  })
}
`, silenceName, startsAt, endsAt, silComment, tplName, tplName, tplInterval)
}
