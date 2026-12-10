package tencentcloud

import (
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var testAccProviders map[string]*schema.Provider
var testAccProvider *schema.Provider

const (
	ACCOUNT_TYPE_INTERNATIONAL        = "INTERNATIONAL"
	ACCOUNT_TYPE_PREPAY               = "PREPAY"
	ACCOUNT_TYPE_COMMON               = "COMMON"
	ACCOUNT_TYPE_PRIVATE              = "PRIVATE"
	ACCOUNT_TYPE_SUB_ACCOUNT          = "SUB_ACCOUNT"
	ACCOUNT_TYPE_SMS                  = "SMS"
	ACCOUNT_TYPE_SES                  = "SES"
	ACCOUNT_TYPE_TSF                  = "TSF"
	INTERNATIONAL_PROVIDER_SECRET_ID  = "TENCENTCLOUD_SECRET_ID_INTERNATIONAL"
	INTERNATIONAL_PROVIDER_SECRET_KEY = "TENCENTCLOUD_SECRET_KEY_INTERNATIONAL"
	PREPAY_PROVIDER_SECRET_ID         = "TENCENTCLOUD_SECRET_ID_PREPAY"
	PREPAY_PROVIDER_SECRET_KEY        = "TENCENTCLOUD_SECRET_KEY_PREPAY"
	PRIVATE_PROVIDER_SECRET_ID        = "TENCENTCLOUD_SECRET_ID_PRIVATE"
	PRIVATE_PROVIDER_SECRET_KEY       = "TENCENTCLOUD_SECRET_KEY_PRIVATE"
	COMMON_PROVIDER_SECRET_ID         = "TENCENTCLOUD_SECRET_ID_COMMON"
	COMMON_PROVIDER_SECRET_KEY        = "TENCENTCLOUD_SECRET_KEY_COMMON"
	SUB_ACCOUNT_PROVIDER_SECRET_ID    = "TENCENTCLOUD_SECRET_ID_SUB_ACCOUNT"
	SUB_ACCOUNT_PROVIDER_SECRET_KEY   = "TENCENTCLOUD_SECRET_KEY_SUB_ACCOUNT"
	SMS_PROVIDER_SECRET_ID            = "TENCENTCLOUD_SECRET_ID_SMS"
	SMS_PROVIDER_SECRET_KEY           = "TENCENTCLOUD_SECRET_KEY_SMS"
	TSF_PROVIDER_SECRET_ID            = "TENCENTCLOUD_SECRET_ID_TSF"
	TSF_PROVIDER_SECRET_KEY           = "TENCENTCLOUD_SECRET_KEY_TSF"
)

func init() {
	testAccProvider = Provider()
	testAccProviders = map[string]*schema.Provider{
		"tencentcloudenterprise": testAccProvider,
	}
	if envProject := os.Getenv("QCI_JOB_ID"); envProject != "" {
		envNum := os.Getenv("QCI_BUILD_NUMBER")
		envId := os.Getenv("QCI_BUILD_ID")
		reqCli := fmt.Sprintf("Terraform-%s/%s-%s", envProject, envNum, envId)
		_ = os.Setenv(connectivity.REQUEST_CLIENT, reqCli)
	}
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func TestProviderImpl(t *testing.T) {
	var _ = Provider()
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv(PROVIDER_SECRET_ID); v == "" {
		t.Fatalf("%v must be set for acceptance tests\n", PROVIDER_SECRET_ID)
	}
	if v := os.Getenv(PROVIDER_SECRET_KEY); v == "" {
		t.Fatalf("%v must be set for acceptance tests\n", PROVIDER_SECRET_KEY)
	}
	if v := os.Getenv(PROVIDER_REGION); v == "" {
		log.Printf("[INFO] Testing: Using %s as test region", defaultRegion)
		_ = os.Setenv(PROVIDER_REGION, defaultRegion)
	}
	if v := os.Getenv(COMMON_PROVIDER_SECRET_ID); v != "" {
		_ = os.Setenv(PROVIDER_SECRET_ID, v)
	}
	if v := os.Getenv(COMMON_PROVIDER_SECRET_KEY); v != "" {
		_ = os.Setenv(PROVIDER_SECRET_KEY, v)
	}
}

func testAccStepPreConfigSetTempAKSK(t *testing.T, accountType string) {
	testAccPreCheckCommon(t, accountType)
}

func testAccStepSetRegion(t *testing.T, region string) {
	_ = os.Setenv(PROVIDER_REGION, region)
}

func testAccPreCheckCommon(t *testing.T, accountType string) {
	if v := os.Getenv(PROVIDER_REGION); v == "" {
		log.Printf("[INFO] Testing: Using %s as test region", defaultRegion)
		_ = os.Setenv(PROVIDER_REGION, defaultRegion)
	}
	switch accountType {
	case ACCOUNT_TYPE_INTERNATIONAL:
		setAccountEnv(t, INTERNATIONAL_PROVIDER_SECRET_ID, INTERNATIONAL_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_PREPAY:
		setAccountEnv(t, PREPAY_PROVIDER_SECRET_ID, PREPAY_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_PRIVATE:
		setAccountEnv(t, PRIVATE_PROVIDER_SECRET_ID, PRIVATE_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_COMMON:
		setAccountEnv(t, COMMON_PROVIDER_SECRET_ID, COMMON_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_SUB_ACCOUNT:
		setAccountEnv(t, SUB_ACCOUNT_PROVIDER_SECRET_ID, SUB_ACCOUNT_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_SMS:
		setAccountEnv(t, SMS_PROVIDER_SECRET_ID, SMS_PROVIDER_SECRET_KEY)
	case ACCOUNT_TYPE_TSF:
		setAccountEnv(t, TSF_PROVIDER_SECRET_ID, TSF_PROVIDER_SECRET_KEY)
	default:
		if v := os.Getenv(PROVIDER_SECRET_ID); v == "" {
			t.Fatalf("%v must be set for acceptance tests\n", PROVIDER_SECRET_ID)
		}
		if v := os.Getenv(PROVIDER_SECRET_KEY); v == "" {
			t.Fatalf("%v must be set for acceptance tests\n", PROVIDER_SECRET_KEY)
		}
	}
}

func setAccountEnv(t *testing.T, idEnv, keyEnv string) {
	secretId := os.Getenv(idEnv)
	secretKey := os.Getenv(keyEnv)
	if secretId == "" || secretKey == "" {
		t.Fatalf("%v and %v must be set for acceptance tests\n", idEnv, keyEnv)
	}
	_ = os.Setenv(PROVIDER_SECRET_ID, secretId)
	_ = os.Setenv(PROVIDER_SECRET_KEY, secretKey)
}

func testAccCheckTencentCloudDataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("data source ID not set")
		}
		return nil
	}
}

func testAccStepTimeSleepDuration(d time.Duration) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		time.Sleep(d)
		return nil
	}
}
