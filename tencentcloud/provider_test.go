package tencentcloud

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	common2 "terraform-provider-tencentcloudenterprise/sdk/common"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
)

var persistResource = regexp.MustCompile("^(keep|Default)")

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

var testAccProviders map[string]*schema.Provider
var testAccProvider *schema.Provider

func init() {
	testAccProvider = Provider()
	testAccProviders = map[string]*schema.Provider{
		"tencentcloudenterprise": testAccProvider,
	}
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	for _, key := range []string{PROVIDER_SECRET_ID, PROVIDER_SECRET_KEY, PROVIDER_REGION, PROVIDER_DOMAIN} {
		if os.Getenv(key) == "" {
			t.Fatalf("%s must be set for acceptance tests", key)
		}
	}
}

func sharedClientForRegion(region string) (interface{}, error) {
	secretId := os.Getenv(PROVIDER_SECRET_ID)
	secretKey := os.Getenv(PROVIDER_SECRET_KEY)
	if secretId == "" || secretKey == "" {
		return nil, fmt.Errorf("%s and %s must be set", PROVIDER_SECRET_ID, PROVIDER_SECRET_KEY)
	}
	client := &connectivity.TencentCloudClient{
		Credential: common.NewTokenCredential(
			secretId,
			secretKey,
			os.Getenv(PROVIDER_SECURITY_TOKEN),
		),
		CredentialTce: common2.NewTokenCredential(
			secretId,
			secretKey,
			os.Getenv(PROVIDER_SECURITY_TOKEN),
		),
		Region:   region,
		Protocol: os.Getenv(PROVIDER_PROTOCOL),
		Domain:   os.Getenv(PROVIDER_DOMAIN),
	}
	return &TencentCloudClient{apiV3Conn: client}, nil
}
