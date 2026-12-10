/*
Provides a resource to configure postgresql instance parameters.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_parameters" "example" {
	  db_instance_id = "postgres-xxxxxxxx"

	  param_list {
	    name           = "max_connections"
	    expected_value = "500"
	  }
	}

```

# Import

PostgreSQL parameters can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_parameters.example postgres-xxxxxxxx
```
*/
package tencentcloud

import (
	"context"
	"fmt"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_parameters", CNDescription{
		TerraformTypeCN: "PostgreSQL 实例参数配置",
		DescriptionCN:   "提供 PostgreSQL 实例参数配置资源，用于批量修改和查询实例的运行参数。",
		AttributesCN: map[string]string{
			"db_instance_id": "PostgreSQL 实例 ID",
			"param_list":     "待修改的参数集合",
			"name":           "参数名",
			"expected_value": "期望修改的参数值（字符串形式）",
			"need_restart":   "是否包含修改后需要重启生效的参数",
		},
	})
}

func resourceTencentCloudPostgresqlParameters() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlParametersCreate,
		Read:   resourceTencentCloudPostgresqlParametersRead,
		Update: resourceTencentCloudPostgresqlParametersUpdate,
		Delete: resourceTencentCloudPostgresqlParametersDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to configure postgresql instance parameters.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"param_list": {
				Type:        schema.TypeSet,
				Required:    true,
				Description: "Parameters to modify and their expected values.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Parameter name.",
						},
						"expected_value": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Expected parameter value as a string.",
						},
					},
				},
			},
			"need_restart": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Whether any configured parameter requires instance restart to take effect.",
			},
		},
	}
}

func resourceTencentCloudPostgresqlParametersCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_parameters.create")()
	defer inconsistentCheck(d, meta)()

	d.SetId(d.Get("db_instance_id").(string))
	return resourceTencentCloudPostgresqlParametersUpdate(d, meta)
}

func resourceTencentCloudPostgresqlParametersRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_parameters.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	var details []*postgresql.ParamInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDBInstanceParameters(ctx, instanceId, "")
		if e != nil {
			return retryError(e)
		}
		details = res
		return nil
	})
	if err != nil {
		return err
	}

	if len(details) == 0 {
		_, has, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
		if e != nil {
			return e
		}
		if !has {
			d.SetId("")
			return nil
		}
	}

	configuredNames := map[string]bool{}
	if v, ok := d.GetOk("param_list"); ok {
		for _, item := range v.(*schema.Set).List() {
			m := item.(map[string]interface{})
			if name, ok := m["name"].(string); ok && name != "" {
				configuredNames[name] = true
			}
		}
	}

	needRestart := false
	paramList := make([]map[string]interface{}, 0)
	for _, item := range details {
		if item == nil || item.Name == nil {
			continue
		}
		if len(configuredNames) > 0 && !configuredNames[*item.Name] {
			continue
		}
		entry := map[string]interface{}{
			"name": *item.Name,
		}
		if item.CurrentValue != nil {
			entry["expected_value"] = *item.CurrentValue
		}
		if item.NeedReboot != nil && *item.NeedReboot {
			needRestart = true
		}
		paramList = append(paramList, entry)
	}

	_ = d.Set("db_instance_id", instanceId)
	_ = d.Set("param_list", paramList)
	_ = d.Set("need_restart", needRestart)
	return nil
}

func resourceTencentCloudPostgresqlParametersUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_parameters.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	if d.HasChange("param_list") || d.IsNewResource() {
		oldIf, newIf := d.GetChange("param_list")
		oldSet := oldIf.(*schema.Set)
		newSet := newIf.(*schema.Set)
		changed := newSet.Difference(oldSet).List()
		if d.IsNewResource() {
			changed = newSet.List()
		}

		if len(changed) > 0 {
			currentParams := map[string]string{}
			if details, e := service.DescribePostgresqlDBInstanceParameters(ctx, instanceId, ""); e == nil {
				for _, p := range details {
					if p != nil && p.Name != nil && p.CurrentValue != nil {
						currentParams[*p.Name] = *p.CurrentValue
					}
				}
			}
			entries := make([]*postgresql.ParamEntry, 0, len(changed))
			for _, item := range changed {
				m := item.(map[string]interface{})
				name := m["name"].(string)
				expected := m["expected_value"].(string)
				if cur, ok := currentParams[name]; ok && cur == expected {
					continue
				}
				entries = append(entries, &postgresql.ParamEntry{
					Name:          helper.String(name),
					ExpectedValue: helper.String(expected),
				})
			}

			if len(entries) > 0 {
				var taskId *int64
				err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
					tId, e := service.ModifyPostgresqlDBInstanceParameters(ctx, instanceId, entries)
					if e != nil {
						return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
					}
					taskId = tId
					return nil
				})
				if err != nil {
					return err
				}

				if taskId != nil && *taskId > 0 {
					uTaskId := uint64(*taskId)
					err = resource.Retry(3*writeRetryTimeout, func() *resource.RetryError {
						tasks, e := service.DescribePostgresqlTasks(ctx, instanceId, &uTaskId)
						if e != nil {
							return retryError(e)
						}
						if len(tasks) == 0 {
							return resource.RetryableError(fmt.Errorf("waiting for modify parameters task %d to appear", uTaskId))
						}
						t := tasks[0]
						if t.Status != nil && *t.Status == "Success" {
							return nil
						}
						if t.Status != nil && *t.Status == "Fail" {
							return resource.NonRetryableError(fmt.Errorf("modify parameters task %d failed", uTaskId))
						}
						return resource.RetryableError(fmt.Errorf("waiting for modify parameters task %d, status=%s", uTaskId, helper.PString(t.Status)))
					})
					if err != nil {
						return err
					}
					if err := service.CheckDBInstanceStatus(ctx, instanceId); err != nil {
						return err
					}
				}
			}
		}
	}

	return resourceTencentCloudPostgresqlParametersRead(d, meta)
}

func resourceTencentCloudPostgresqlParametersDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_parameters.delete")()
	defer inconsistentCheck(d, meta)()

	return nil
}
