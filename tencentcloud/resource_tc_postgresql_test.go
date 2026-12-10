package tencentcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestPostgresqlProviderValidation(t *testing.T) {
	p := Provider()
	if err := p.InternalValidate(); err != nil {
		t.Fatalf("Provider().InternalValidate() failed: %v", err)
	}

	expectedDataSources := []string{
		"tencentcloudenterprise_postgresql_regions",
		"tencentcloudenterprise_postgresql_zones",
		"tencentcloudenterprise_postgresql_db_versions",
		"tencentcloudenterprise_postgresql_db_instance_classes",
		"tencentcloudenterprise_postgresql_instances",
		"tencentcloudenterprise_postgresql_default_parameters",
	}
	for _, ds := range expectedDataSources {
		if _, ok := p.DataSourcesMap[ds]; !ok {
			t.Errorf("data source %s not registered in Provider().DataSourcesMap", ds)
		}
		if _, ok := DataDescriptionProviders[ds]; !ok {
			t.Errorf("data source %s missing CNDescription in DataDescriptionProviders", ds)
		}
	}

	expectedResources := []string{
		"tencentcloudenterprise_postgresql_instance",
		"tencentcloudenterprise_postgresql_account",
		"tencentcloudenterprise_postgresql_database",
		"tencentcloudenterprise_postgresql_security_group_config",
		"tencentcloudenterprise_postgresql_instance_network_access",
		"tencentcloudenterprise_postgresql_parameters",
		"tencentcloudenterprise_postgresql_backup_plan_config",
		"tencentcloudenterprise_postgresql_instance_ha_config",
	}
	for _, res := range expectedResources {
		if _, ok := p.ResourcesMap[res]; !ok {
			t.Errorf("resource %s not registered in Provider().ResourcesMap", res)
		}
		if _, ok := ResourceDescriptionProviders[res]; !ok {
			t.Errorf("resource %s missing CNDescription in ResourceDescriptionProviders", res)
		}
	}

	instRes := p.ResourcesMap["tencentcloudenterprise_postgresql_instance"]
	if instRes == nil {
		t.Fatal("tencentcloudenterprise_postgresql_instance missing from ResourcesMap")
	}
	for _, field := range []string{"storage_type", "platform_project_id", "category", "deletion_protection", "cpu", "memory", "storage", "db_node_set"} {
		if _, ok := instRes.Schema[field]; !ok {
			t.Errorf("expected schema field %q on tencentcloudenterprise_postgresql_instance", field)
		}
	}
	if def := instRes.Schema["storage_type"].Default; def != POSTGRESQL_STORAGE_TYPE_CLOUD_TCS {
		t.Errorf("expected storage_type default CLOUD_TCS, got %v", def)
	}
	if _, ok := instRes.Schema["public_access_switch"]; ok {
		t.Errorf("unexpected unsupported field public_access_switch on tencentcloudenterprise_postgresql_instance")
	}

	// Verify TCE SDK request serialization for critical TCE fields
	createReq := postgresql.NewCreateInstancesRequest()
	createReq.StorageType = helper.String(POSTGRESQL_STORAGE_TYPE_CLOUD_TCS)
	createReq.PlatformProjectId = helper.String("pr-test123")
	createReq.DBMajorVersion = helper.String("15")
	var createMap map[string]interface{}
	if err := json.Unmarshal([]byte(createReq.ToJsonString()), &createMap); err != nil {
		t.Fatalf("unmarshal CreateInstancesRequest JSON failed: %v", err)
	}
	if createMap["StorageType"] != POSTGRESQL_STORAGE_TYPE_CLOUD_TCS {
		t.Errorf("expected StorageType=CLOUD_TCS, got %v", createMap["StorageType"])
	}
	if createMap["PlatformProjectId"] != "pr-test123" {
		t.Errorf("expected PlatformProjectId=pr-test123, got %v", createMap["PlatformProjectId"])
	}

	specReq := postgresql.NewModifyDBInstanceSpecRequest()
	specReq.DBInstanceId = helper.String("postgres-test")
	specReq.Memory = helper.Uint64(4)
	specReq.Storage = helper.Uint64(40)
	specReq.CpuCores = helper.Float64(2.0)
	var specMap map[string]interface{}
	if err := json.Unmarshal([]byte(specReq.ToJsonString()), &specMap); err != nil {
		t.Fatalf("unmarshal ModifyDBInstanceSpecRequest JSON failed: %v", err)
	}
	if specMap["CpuCores"] != float64(2.0) {
		t.Errorf("expected CpuCores=2.0, got %v", specMap["CpuCores"])
	}

	autoRenewReq := postgresql.NewSetAutoRenewFlagRequest()
	autoRenewReq.DBInstanceIdSet = []*string{helper.String("postgres-test")}
	autoRenewReq.AutoRenewFlag = helper.IntInt64(1)
	var autoRenewMap map[string]interface{}
	if err := json.Unmarshal([]byte(autoRenewReq.ToJsonString()), &autoRenewMap); err != nil {
		t.Fatalf("unmarshal SetAutoRenewFlagRequest JSON failed: %v", err)
	}
	if autoRenewMap["AutoRenewFlag"] != float64(1) {
		t.Errorf("expected AutoRenewFlag=1, got %v", autoRenewMap["AutoRenewFlag"])
	}

	renewReq := postgresql.NewRenewInstanceRequest()
	renewReq.DBInstanceId = helper.String("postgres-test")
	renewReq.Period = helper.IntInt64(12)
	var renewMap map[string]interface{}
	if err := json.Unmarshal([]byte(renewReq.ToJsonString()), &renewMap); err != nil {
		t.Fatalf("unmarshal RenewInstanceRequest JSON failed: %v", err)
	}
	if renewMap["DBInstanceId"] != "postgres-test" || renewMap["Period"] != float64(12) {
		t.Errorf("unexpected RenewInstanceRequest payload: %v", renewMap)
	}

	chargeTypeReq := postgresql.NewModifyDBInstanceChargeTypeRequest()
	chargeTypeReq.DBInstanceId = helper.String("postgres-test")
	chargeTypeReq.InstanceChargeType = helper.String(COMMON_PAYTYPE_PREPAID)
	chargeTypeReq.Period = helper.IntInt64(3)
	chargeTypeReq.AutoRenewFlag = helper.IntInt64(1)
	var chargeTypeMap map[string]interface{}
	if err := json.Unmarshal([]byte(chargeTypeReq.ToJsonString()), &chargeTypeMap); err != nil {
		t.Fatalf("unmarshal ModifyDBInstanceChargeTypeRequest JSON failed: %v", err)
	}
	if chargeTypeMap["InstanceChargeType"] != COMMON_PAYTYPE_PREPAID || chargeTypeMap["Period"] != float64(3) {
		t.Errorf("unexpected ModifyDBInstanceChargeTypeRequest payload: %v", chargeTypeMap)
	}

	projPlatReq := postgresql.NewModifyDBInstancesProjectRequest()
	projPlatReq.DBInstanceIdSet = []*string{helper.String("postgres-test")}
	projPlatReq.PlatformProjectId = helper.String("pr-test123")
	var projPlatMap map[string]interface{}
	if err := json.Unmarshal([]byte(projPlatReq.ToJsonString()), &projPlatMap); err != nil {
		t.Fatalf("unmarshal ModifyDBInstancesProjectRequest (platform) JSON failed: %v", err)
	}
	if projPlatMap["PlatformProjectId"] != "pr-test123" {
		t.Errorf("expected PlatformProjectId=pr-test123, got %v", projPlatMap["PlatformProjectId"])
	}
	if _, exists := projPlatMap["ProjectId"]; exists {
		t.Errorf("expected ProjectId omitted when unset, got %v", projPlatMap["ProjectId"])
	}

	projIdReq := postgresql.NewModifyDBInstancesProjectRequest()
	projIdReq.DBInstanceIdSet = []*string{helper.String("postgres-test")}
	projIdReq.ProjectId = helper.String("1001")
	var projIdMap map[string]interface{}
	if err := json.Unmarshal([]byte(projIdReq.ToJsonString()), &projIdMap); err != nil {
		t.Fatalf("unmarshal ModifyDBInstancesProjectRequest (project_id) JSON failed: %v", err)
	}
	if projIdMap["ProjectId"] != "1001" {
		t.Errorf("expected ProjectId=1001, got %v", projIdMap["ProjectId"])
	}

	tagResourceName := BuildTagResourceName("postgres", "DBInstanceId", "ap-beijing", "postgres-test")
	expectedTagResourceName := "qcs::postgres:ap-beijing:uin/:DBInstanceId/postgres-test"
	if tagResourceName != expectedTagResourceName {
		t.Errorf("expected tag resource name %q, got %q", expectedTagResourceName, tagResourceName)
	}
}

func TestAccTencentCloudPostgresqlDataSources_basic(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccPostgresqlDataSourcesConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_regions.test"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_postgresql_regions.test", "region_set.#"),
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_zones.test"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_postgresql_zones.test", "zone_set.#"),
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_db_versions.test"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_postgresql_db_versions.test", "version_set.#"),
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_db_instance_classes.test"),
					resource.TestCheckResourceAttrSet("data.tencentcloudenterprise_postgresql_db_instance_classes.test", "class_info_set.#"),
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_instances.test"),
				),
			},
		},
	})
}

func TestAccTencentCloudPostgresqlInstance_basic(t *testing.T) {
	t.Parallel()
	resourceName := "tencentcloudenterprise_postgresql_instance.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckPostgresqlInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPostgresqlInstanceCreateConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPostgresqlInstanceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", "tf-acc-pg-basic"),
					resource.TestCheckResourceAttr(resourceName, "storage_type", "CLOUD_TCS"),
					resource.TestCheckResourceAttr(resourceName, "db_engine", "postgresql"),
					resource.TestCheckResourceAttr(resourceName, "db_major_version", "17"),
					resource.TestCheckResourceAttr(resourceName, "memory", "2"),
					resource.TestCheckResourceAttr(resourceName, "storage", "20"),
					resource.TestCheckResourceAttrSet(resourceName, "private_access_ip"),
					resource.TestCheckResourceAttrSet(resourceName, "private_access_port"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_account.test", "user_name", "tf_acc_user"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_account.test", "remark", "tf_acc_account"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_database.test", "database_name", "tf_acc_db"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_database.test", "database_owner", "tf_acc_user"),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_postgresql_security_group_config.test", "security_group_id_set.#"),
					resource.TestCheckResourceAttrSet("tencentcloudenterprise_postgresql_parameters.test", "param_list.#"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_backup_plan_config.test", "base_backup_retention_period", "7"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_instance_ha_config.test", "sync_mode", "Async"),
					testAccCheckTencentCloudDataSourceID("data.tencentcloudenterprise_postgresql_instances.by_id"),
					resource.TestCheckResourceAttr("data.tencentcloudenterprise_postgresql_instances.by_id", "instance_list.#", "1"),
				),
			},
			{
				Config: testAccPostgresqlInstanceUpdateConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPostgresqlInstanceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", "tf-acc-pg-updated"),
					resource.TestCheckResourceAttr(resourceName, "deletion_protection", "true"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_account.test", "remark", "tf_acc_account_updated"),
					resource.TestCheckResourceAttr("tencentcloudenterprise_postgresql_database.test", "database_owner", "root"),
				),
			},
			{
				Config: testAccPostgresqlInstanceDisableDeleteProtectConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPostgresqlInstanceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "deletion_protection", "false"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_password", "root_user", "period", "wait_switch", "switch_start_time", "switch_end_time"},
			},
		},
	})
}

func testAccCheckPostgresqlInstanceExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("resource %s not found", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s ID is not set", n)
		}
		logId := getLogId(contextNil)
		ctx := context.WithValue(context.TODO(), logIdKey, logId)
		service := PostgresqlService{client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn}
		_, has, err := service.DescribePostgresqlInstanceById(ctx, rs.Primary.ID)
		if err != nil {
			return err
		}
		if !has {
			return fmt.Errorf("postgresql instance %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckPostgresqlInstanceDestroy(s *terraform.State) error {
	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: testAccProvider.Meta().(*TencentCloudClient).apiV3Conn}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "tencentcloudenterprise_postgresql_instance" {
			continue
		}
		_, has, err := service.DescribePostgresqlInstanceById(ctx, rs.Primary.ID)
		if err != nil {
			return err
		}
		if has {
			return fmt.Errorf("postgresql instance %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

const testAccPostgresqlDataSourcesConfig = `
data "tencentcloudenterprise_postgresql_regions" "test" {}

data "tencentcloudenterprise_postgresql_zones" "test" {
  storage_type = "CLOUD_TCS"
}

data "tencentcloudenterprise_postgresql_db_versions" "test" {
  storage_type     = "CLOUD_TCS"
  db_engine        = "postgresql"
  db_major_version = "17"
}

data "tencentcloudenterprise_postgresql_db_instance_classes" "test" {
  zone             = data.tencentcloudenterprise_postgresql_zones.test.zone_set[0].zone
  db_engine        = "postgresql"
  db_major_version = "17"
  storage_type     = "CLOUD_TCS"
}

data "tencentcloudenterprise_postgresql_instances" "test" {}
`

func testAccPostgresqlZone() string {
	if z := os.Getenv("TENCENTCLOUD_ZONE"); z != "" {
		return z
	}
	if r := os.Getenv("TENCENTCLOUD_REGION"); r != "" {
		return r + "-1"
	}
	return defaultRegion + "-1"
}

func testAccPostgresqlBaseInfraConfig() string {
	return fmt.Sprintf(`
resource "tencentcloudenterprise_vpc" "pg_vpc" {
  name       = "tf-acc-pg-vpc"
  cidr_block = "10.0.0.0/16"
}

resource "tencentcloudenterprise_vpc_subnet" "pg_subnet" {
  name              = "tf-acc-pg-subnet"
  availability_zone = %q
  vpc_id            = tencentcloudenterprise_vpc.pg_vpc.id
  cidr_block        = "10.0.0.0/24"
  is_multicast      = false
}

resource "tencentcloudenterprise_vpc_security_group" "pg_sg" {
  name        = "tf-acc-pg-sg"
  description = "tf acc pg security group"
}
`, testAccPostgresqlZone())
}

func testAccPostgresqlInstanceCreateConfig() string {
	return testAccPostgresqlBaseInfraConfig() + fmt.Sprintf(`
resource "tencentcloudenterprise_postgresql_instance" "test" {
  name                = "tf-acc-pg-basic"
  availability_zone   = %q
  charge_type         = "POSTPAID_BY_HOUR"
  vpc_id              = tencentcloudenterprise_vpc.pg_vpc.id
  subnet_id           = tencentcloudenterprise_vpc_subnet.pg_subnet.id
  db_engine           = "postgresql"
  db_major_version    = "17"
  storage_type        = "CLOUD_TCS"
  root_user           = "root"
  root_password       = "TfAccTest@123456"
  charset             = "UTF8"
  memory              = 2
  cpu                 = 1
  storage             = 20
  deletion_protection = false
}

resource "tencentcloudenterprise_postgresql_account" "test" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.test.id
  user_name      = "tf_acc_user"
  password       = "TfAccTest@123456"
  type           = "normal"
  remark         = "tf_acc_account"
}

resource "tencentcloudenterprise_postgresql_database" "test" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.test.id
  database_name  = "tf_acc_db"
  database_owner = tencentcloudenterprise_postgresql_account.test.user_name
  encoding       = "UTF8"
}

resource "tencentcloudenterprise_postgresql_security_group_config" "test" {
  db_instance_id        = tencentcloudenterprise_postgresql_instance.test.id
  security_group_id_set = [tencentcloudenterprise_vpc_security_group.pg_sg.id]
}

resource "tencentcloudenterprise_postgresql_parameters" "test" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.test.id
  param_list {
    name           = "log_min_duration_statement"
    expected_value = "2000"
  }
}

resource "tencentcloudenterprise_postgresql_backup_plan_config" "test" {
  db_instance_id               = tencentcloudenterprise_postgresql_instance.test.id
  min_backup_start_time        = "01:00:00"
  max_backup_start_time        = "02:00:00"
  base_backup_retention_period = 7
  backup_period                = ["monday", "wednesday", "friday"]
}

resource "tencentcloudenterprise_postgresql_instance_ha_config" "test" {
  instance_id         = tencentcloudenterprise_postgresql_instance.test.id
  sync_mode           = "Async"
  max_standby_latency = 10737418240
  max_standby_lag     = 10
}

data "tencentcloudenterprise_postgresql_instances" "by_id" {
  id = tencentcloudenterprise_postgresql_instance.test.id
}
`, testAccPostgresqlZone())
}

func testAccPostgresqlInstanceUpdateConfig() string {
	return testAccPostgresqlBaseInfraConfig() + fmt.Sprintf(`
resource "tencentcloudenterprise_postgresql_instance" "test" {
  name                = "tf-acc-pg-updated"
  availability_zone   = %q
  charge_type         = "POSTPAID_BY_HOUR"
  vpc_id              = tencentcloudenterprise_vpc.pg_vpc.id
  subnet_id           = tencentcloudenterprise_vpc_subnet.pg_subnet.id
  db_engine           = "postgresql"
  db_major_version    = "17"
  storage_type        = "CLOUD_TCS"
  root_user           = "root"
  root_password       = "TfAccTest@123456"
  charset             = "UTF8"
  memory              = 2
  cpu                 = 1
  storage             = 20
  deletion_protection = true
}

resource "tencentcloudenterprise_postgresql_account" "test" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.test.id
  user_name      = "tf_acc_user"
  password       = "TfAccTest@123456"
  type           = "normal"
  remark         = "tf_acc_account_updated"
}

resource "tencentcloudenterprise_postgresql_database" "test" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.test.id
  database_name  = "tf_acc_db"
  database_owner = "root"
  encoding       = "UTF8"
}
`, testAccPostgresqlZone())
}

func testAccPostgresqlInstanceDisableDeleteProtectConfig() string {
	return testAccPostgresqlBaseInfraConfig() + fmt.Sprintf(`
resource "tencentcloudenterprise_postgresql_instance" "test" {
  name                = "tf-acc-pg-updated"
  availability_zone   = %q
  charge_type         = "POSTPAID_BY_HOUR"
  vpc_id              = tencentcloudenterprise_vpc.pg_vpc.id
  subnet_id           = tencentcloudenterprise_vpc_subnet.pg_subnet.id
  db_engine           = "postgresql"
  db_major_version    = "17"
  storage_type        = "CLOUD_TCS"
  root_user           = "root"
  root_password       = "TfAccTest@123456"
  charset             = "UTF8"
  memory              = 2
  cpu                 = 1
  storage             = 20
  deletion_protection = false
}
`, testAccPostgresqlZone())
}
