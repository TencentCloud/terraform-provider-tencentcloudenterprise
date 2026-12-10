/*
Provides a resource to create a postgresql instance ha config.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_instance_ha_config" "example" {
	  instance_id              = "postgres-xxxxxxxx"
	  sync_mode                = "Semi-sync"
	  max_standby_latency      = 10737418240
	  max_standby_lag          = 10
	  max_sync_standby_latency = 52428800
	  max_sync_standby_lag     = 5
	}

```

# Import

PostgreSQL instance HA config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance_ha_config.example postgres-xxxxxxxx
```
*/
package tencentcloud

import (
	"context"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_instance_ha_config", CNDescription{
		TerraformTypeCN: "PostgreSQL 高可用配置",
		DescriptionCN:   "提供 PostgreSQL 实例高可用配置资源，用于设置主备复制模式及主备切换延迟阈值。",
		AttributesCN: map[string]string{
			"instance_id":              "PostgreSQL 实例 ID",
			"sync_mode":                "主从同步方式，支持 Async 和 Semi-sync",
			"max_standby_latency":      "高可用备机最大延迟数据量（字节）",
			"max_standby_lag":          "高可用备机最大延迟时间（秒）",
			"max_sync_standby_latency": "同步备机最大延迟数据量（字节）",
			"max_sync_standby_lag":     "同步备机最大延迟时间（秒）",
		},
	})
}

func resourceTencentCloudPostgresqlInstanceHaConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlInstanceHaConfigCreate,
		Read:   resourceTencentCloudPostgresqlInstanceHaConfigRead,
		Update: resourceTencentCloudPostgresqlInstanceHaConfigUpdate,
		Delete: resourceTencentCloudPostgresqlInstanceHaConfigDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql instance ha config.",
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"sync_mode": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_HA_SYNC_MODE),
				Description:  "Master-slave replication mode. Valid values: `Async`, `Semi-sync`.",
			},
			"max_standby_latency": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Maximum standby latency in bytes.",
			},
			"max_standby_lag": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Maximum standby lag in seconds.",
			},
			"max_sync_standby_latency": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Maximum synchronous standby latency in bytes.",
			},
			"max_sync_standby_lag": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Maximum synchronous standby lag in seconds.",
			},
		},
	}
}

func resourceTencentCloudPostgresqlInstanceHaConfigCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_ha_config.create")()
	defer inconsistentCheck(d, meta)()

	d.SetId(d.Get("instance_id").(string))
	return resourceTencentCloudPostgresqlInstanceHaConfigUpdate(d, meta)
}

func resourceTencentCloudPostgresqlInstanceHaConfigRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_ha_config.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	var haResp *postgresql.DescribeDBInstanceHAConfigResponse
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDBInstanceHAConfig(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		haResp = res
		return nil
	})
	if err != nil {
		return err
	}

	if haResp == nil || haResp.Response == nil {
		d.SetId("")
		return nil
	}

	r := haResp.Response
	_ = d.Set("instance_id", instanceId)
	if r.SyncMode != nil {
		_ = d.Set("sync_mode", *r.SyncMode)
	}
	if r.MaxStandbyLatency != nil {
		_ = d.Set("max_standby_latency", int(*r.MaxStandbyLatency))
	}
	if r.MaxStandbyLag != nil {
		_ = d.Set("max_standby_lag", int(*r.MaxStandbyLag))
	}
	if r.MaxSyncStandbyLatency != nil {
		_ = d.Set("max_sync_standby_latency", int(*r.MaxSyncStandbyLatency))
	}
	if r.MaxSyncStandbyLag != nil {
		_ = d.Set("max_sync_standby_lag", int(*r.MaxSyncStandbyLag))
	}

	return nil
}

func resourceTencentCloudPostgresqlInstanceHaConfigUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_ha_config.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	request := postgresql.NewModifyDBInstanceHAConfigRequest()
	request.DBInstanceId = &instanceId
	request.SyncMode = helper.String(d.Get("sync_mode").(string))
	request.MaxStandbyLatency = helper.IntUint64(d.Get("max_standby_latency").(int))
	request.MaxStandbyLag = helper.IntUint64(d.Get("max_standby_lag").(int))

	if v, ok := d.GetOkExists("max_sync_standby_latency"); ok {
		request.MaxSyncStandbyLatency = helper.IntUint64(v.(int))
	}
	if v, ok := d.GetOkExists("max_sync_standby_lag"); ok {
		request.MaxSyncStandbyLag = helper.IntUint64(v.(int))
	}

	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.ModifyPostgresqlDBInstanceHAConfig(ctx, request); e != nil {
			return retryError(e)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return resourceTencentCloudPostgresqlInstanceHaConfigRead(d, meta)
}

func resourceTencentCloudPostgresqlInstanceHaConfigDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_ha_config.delete")()
	defer inconsistentCheck(d, meta)()

	return nil
}
