/*
Provides a resource to create a postgresql backup plan config.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_backup_plan_config" "example" {
	  db_instance_id             = "postgres-xxxxxxxx"
	  min_backup_start_time      = "01:00:00"
	  max_backup_start_time      = "02:00:00"
	  base_backup_retention_period = 7
	  backup_period              = ["monday", "wednesday", "friday"]
	}

```

# Import

PostgreSQL backup plan config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_backup_plan_config.example postgres-xxxxxxxx
```
*/
package tencentcloud

import (
	"context"
	"encoding/json"
	"strings"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_backup_plan_config", CNDescription{
		TerraformTypeCN: "PostgreSQL 备份计划配置",
		DescriptionCN:   "提供 PostgreSQL 实例备份计划配置资源，用于设置自动备份时间窗、备份周期及保留天数。",
		AttributesCN: map[string]string{
			"db_instance_id":               "PostgreSQL 实例 ID",
			"min_backup_start_time":        "最早开始备份时间，如 01:00:00",
			"max_backup_start_time":        "最晚开始备份时间，如 02:00:00",
			"base_backup_retention_period": "数据备份保留天数",
			"backup_period":                "每周备份周期，使用小写星期英文名",
		},
	})
}

func resourceTencentCloudPostgresqlBackupPlanConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlBackupPlanConfigCreate,
		Read:   resourceTencentCloudPostgresqlBackupPlanConfigRead,
		Update: resourceTencentCloudPostgresqlBackupPlanConfigUpdate,
		Delete: resourceTencentCloudPostgresqlBackupPlanConfigDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql backup plan config.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"min_backup_start_time": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Earliest time to start a backup.",
			},
			"max_backup_start_time": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Latest time to start a backup.",
			},
			"base_backup_retention_period": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Backup retention period in days.",
			},
			"backup_period": {
				Type:        schema.TypeSet,
				Optional:    true,
				Computed:    true,
				Description: "Backup cycle using lowercase weekday names, e.g. `monday`, `tuesday`.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceTencentCloudPostgresqlBackupPlanConfigCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_backup_plan_config.create")()
	defer inconsistentCheck(d, meta)()

	d.SetId(d.Get("db_instance_id").(string))
	return resourceTencentCloudPostgresqlBackupPlanConfigUpdate(d, meta)
}

func resourceTencentCloudPostgresqlBackupPlanConfigRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_backup_plan_config.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	var plans []*postgresql.BackupPlan
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlBackupPlans(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		plans = res
		return nil
	})
	if err != nil {
		return err
	}

	if len(plans) == 0 || plans[0] == nil {
		d.SetId("")
		return nil
	}

	plan := plans[0]
	_ = d.Set("db_instance_id", instanceId)
	if plan.MinBackupStartTime != nil {
		_ = d.Set("min_backup_start_time", *plan.MinBackupStartTime)
	}
	if plan.MaxBackupStartTime != nil {
		_ = d.Set("max_backup_start_time", *plan.MaxBackupStartTime)
	}
	if plan.BaseBackupRetentionPeriod != nil {
		_ = d.Set("base_backup_retention_period", int(*plan.BaseBackupRetentionPeriod))
	}
	if plan.BackupPeriod != nil && *plan.BackupPeriod != "" {
		var periods []string
		if err := json.Unmarshal([]byte(*plan.BackupPeriod), &periods); err != nil {
			for _, p := range strings.Split(*plan.BackupPeriod, ",") {
				p = strings.TrimSpace(p)
				if p != "" {
					periods = append(periods, p)
				}
			}
		}
		_ = d.Set("backup_period", periods)
	}

	return nil
}

func resourceTencentCloudPostgresqlBackupPlanConfigUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_backup_plan_config.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	request := postgresql.NewModifyBackupPlanRequest()
	request.DBInstanceId = &instanceId

	if v, ok := d.GetOk("min_backup_start_time"); ok {
		request.MinBackupStartTime = helper.String(v.(string))
	}
	if v, ok := d.GetOk("max_backup_start_time"); ok {
		request.MaxBackupStartTime = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("base_backup_retention_period"); ok && v.(int) > 0 {
		request.BaseBackupRetentionPeriod = helper.IntUint64(v.(int))
	}
	if v, ok := d.GetOk("backup_period"); ok {
		request.BackupPeriod = helper.InterfacesStringsPoint(v.(*schema.Set).List())
	}

	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.ModifyPostgresqlBackupPlan(ctx, request); e != nil {
			return retryError(e)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return resourceTencentCloudPostgresqlBackupPlanConfigRead(d, meta)
}

func resourceTencentCloudPostgresqlBackupPlanConfigDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_backup_plan_config.delete")()
	defer inconsistentCheck(d, meta)()

	return nil
}
