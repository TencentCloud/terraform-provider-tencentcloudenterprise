package tencentcloud

import (
	"fmt"
	"os"
	"testing"

	commonTce "terraform-provider-tencentcloudenterprise/sdk/common"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func sharedClientForRegion(region string) (interface{}, error) {
	secretId := os.Getenv(PROVIDER_SECRET_ID)
	if secretId == "" {
		return nil, fmt.Errorf("%s can not be empty", PROVIDER_SECRET_ID)
	}

	secretKey := os.Getenv(PROVIDER_SECRET_KEY)
	if secretKey == "" {
		return nil, fmt.Errorf("%s can not be empty", PROVIDER_SECRET_KEY)
	}

	securityToken := os.Getenv(PROVIDER_SECURITY_TOKEN)
	protocol := os.Getenv(PROVIDER_PROTOCOL)
	domain := os.Getenv(PROVIDER_DOMAIN)

	client := &connectivity.TencentCloudClient{
		Credential: common.NewTokenCredential(
			secretId,
			secretKey,
			securityToken,
		),
		CredentialTce: commonTce.NewTokenCredential(
			secretId,
			secretKey,
			securityToken,
		),
		Region:   region,
		Protocol: protocol,
		Domain:   domain,
	}

	var tcClient TencentCloudClient
	tcClient.apiV3Conn = client

	return &tcClient, nil
}
