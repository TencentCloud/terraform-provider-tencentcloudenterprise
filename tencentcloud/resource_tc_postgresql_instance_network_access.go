/*
Provides a resource to create a postgresql instance network access.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_instance_network_access" "example" {
	  db_instance_id = "postgres-xxxxxxxx"
	  vpc_id         = "vpc-xxxxxxxx"
	  subnet_id      = "subnet-xxxxxxxx"
	  is_assign_vip  = true
	  vip            = "10.0.0.10"
	}

```

# Import

PostgreSQL instance network access can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance_network_access.example postgres-xxxxxxxx#vpc-xxxxxxxx#subnet-xxxxxxxx#10.0.0.10
```
*/
package tencentcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_instance_network_access", CNDescription{
		TerraformTypeCN: "PostgreSQL 实例网络配置",
		DescriptionCN:   "提供 PostgreSQL 实例网络访问配置资源，用于为实例新增或移除 VPC 内网访问地址。",
		AttributesCN: map[string]string{
			"db_instance_id": "PostgreSQL 实例 ID",
			"vpc_id":         "私有网络 VPC ID",
			"subnet_id":      "子网 ID",
			"is_assign_vip":  "是否指定 VIP，true 表示指定 vip 参数，false 表示自动分配",
			"vip":            "目标 VIP 地址",
		},
	})
}

func resourceTencentCloudPostgresqlInstanceNetworkAccess() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlInstanceNetworkAccessCreate,
		Read:   resourceTencentCloudPostgresqlInstanceNetworkAccessRead,
		Delete: resourceTencentCloudPostgresqlInstanceNetworkAccessDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql instance network access.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"vpc_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Unified VPC ID.",
			},
			"subnet_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Subnet ID.",
			},
			"is_assign_vip": {
				Type:        schema.TypeBool,
				Required:    true,
				ForceNew:    true,
				Description: "Whether to assign a specific VIP (`true`) or allocate automatically (`false`).",
			},
			"vip": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Target VIP address.",
			},
		},
	}
}

func resourceTencentCloudPostgresqlInstanceNetworkAccessCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_network_access.create")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	instanceId := d.Get("db_instance_id").(string)
	vpcId := d.Get("vpc_id").(string)
	subnetId := d.Get("subnet_id").(string)
	isAssignVip := d.Get("is_assign_vip").(bool)
	vip := d.Get("vip").(string)

	if isAssignVip && vip == "" {
		return fmt.Errorf("`vip` must be specified when `is_assign_vip` is true")
	}

	request := postgresql.NewCreateDBInstanceNetworkAccessRequest()
	request.DBInstanceId = &instanceId
	request.VpcId = &vpcId
	request.SubnetId = &subnetId
	request.IsAssignVip = &isAssignVip
	if vip != "" {
		request.Vip = &vip
	}

	var taskId *int64
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		flowId, tId, e := service.CreatePostgresqlDBInstanceNetworkAccess(ctx, request)
		if e != nil {
			return retryError(e)
		}
		if tId != nil {
			taskId = tId
		} else {
			taskId = flowId
		}
		return nil
	})
	if err != nil {
		return err
	}

	if taskId != nil && *taskId > 0 {
		uTaskId := uint64(*taskId)
		err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			tasks, e := service.DescribePostgresqlTasks(ctx, instanceId, &uTaskId)
			if e != nil {
				return retryError(e)
			}
			if len(tasks) == 0 {
				return resource.RetryableError(fmt.Errorf("waiting for network access task %d", uTaskId))
			}
			t := tasks[0]
			if t.Status != nil && *t.Status == "Success" {
				if vip == "" && t.TaskDetail != nil && t.TaskDetail.Output != nil {
					var outMap map[string]interface{}
					if jsonErr := json.Unmarshal([]byte(*t.TaskDetail.Output), &outMap); jsonErr == nil {
						if netInfo, ok := outMap["DBInstanceNetInfo"].(map[string]interface{}); ok {
							if ip, ok := netInfo["Ip"].(string); ok && ip != "" {
								vip = ip
							}
						}
					}
				}
				return nil
			}
			if t.Status != nil && *t.Status == "Fail" {
				return resource.NonRetryableError(fmt.Errorf("create network access task %d failed", uTaskId))
			}
			return resource.RetryableError(fmt.Errorf("network access task %d status=%s", uTaskId, helper.PString(t.Status)))
		})
		if err != nil {
			return err
		}
	}

	// Fallback: inspect instance attributes to locate assigned VIP if still empty
	if vip == "" {
		inst, err := service.DescribePostgresqlDBInstanceNetworkAccessById(ctx, instanceId)
		if err != nil {
			return err
		}
		if inst != nil {
			for _, na := range inst.NetworkAccessList {
				if na != nil && helper.PString(na.VpcId) == vpcId && helper.PString(na.SubnetId) == subnetId && helper.PString(na.Vip) != "" {
					vip = *na.Vip
					break
				}
			}
			if vip == "" {
				for _, net := range inst.DBInstanceNetInfo {
					if net != nil && helper.PString(net.VpcId) == vpcId && helper.PString(net.SubnetId) == subnetId && helper.PString(net.Ip) != "" {
						vip = *net.Ip
						break
					}
				}
			}
		}
	}

	d.SetId(strings.Join([]string{instanceId, vpcId, subnetId, vip}, FILED_SP))
	return resourceTencentCloudPostgresqlInstanceNetworkAccessRead(d, meta)
}

func resourceTencentCloudPostgresqlInstanceNetworkAccessRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_network_access.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 4 {
		return fmt.Errorf("invalid postgresql network access id: %s", d.Id())
	}
	instanceId, vpcId, subnetId, vip := parts[0], parts[1], parts[2], parts[3]

	var inst *postgresql.DBInstance
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDBInstanceNetworkAccessById(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		inst = res
		return nil
	})
	if err != nil {
		return err
	}
	if inst == nil {
		d.SetId("")
		return nil
	}

	found := false
	for _, na := range inst.NetworkAccessList {
		if na != nil && helper.PString(na.Vip) == vip && helper.PString(na.VpcId) == vpcId && helper.PString(na.SubnetId) == subnetId {
			found = true
			break
		}
	}
	if !found {
		for _, net := range inst.DBInstanceNetInfo {
			if net != nil && helper.PString(net.Ip) == vip && helper.PString(net.VpcId) == vpcId && helper.PString(net.SubnetId) == subnetId {
				found = true
				break
			}
		}
	}
	if !found {
		d.SetId("")
		return nil
	}

	_ = d.Set("db_instance_id", instanceId)
	_ = d.Set("vpc_id", vpcId)
	_ = d.Set("subnet_id", subnetId)
	_ = d.Set("vip", vip)
	return nil
}

func resourceTencentCloudPostgresqlInstanceNetworkAccessDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance_network_access.delete")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 4 {
		return fmt.Errorf("invalid postgresql network access id: %s", d.Id())
	}
	instanceId, vpcId, subnetId, vip := parts[0], parts[1], parts[2], parts[3]

	var taskId *int64
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		flowId, tId, e := service.DeletePostgresqlDBInstanceNetworkAccess(ctx, instanceId, vpcId, subnetId, vip)
		if e != nil {
			if isPostgresqlNotFoundErr(e) {
				return nil
			}
			return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
		}
		if tId != nil {
			taskId = tId
		} else {
			taskId = flowId
		}
		return nil
	})
	if err != nil {
		return err
	}

	if taskId != nil && *taskId > 0 {
		uTaskId := uint64(*taskId)
		err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			tasks, e := service.DescribePostgresqlTasks(ctx, instanceId, &uTaskId)
			if e != nil {
				return retryError(e)
			}
			if len(tasks) == 0 {
				return resource.RetryableError(fmt.Errorf("waiting for delete network access task %d to appear", uTaskId))
			}
			t := tasks[0]
			if t.Status != nil && *t.Status == "Success" {
				return nil
			}
			if t.Status != nil && *t.Status == "Fail" {
				return resource.NonRetryableError(fmt.Errorf("delete network access task %d failed", uTaskId))
			}
			return resource.RetryableError(fmt.Errorf("waiting for delete network access task %d, status=%s", uTaskId, helper.PString(t.Status)))
		})
		if err != nil {
			return err
		}
	}

	return service.CheckDBInstanceStatus(ctx, instanceId)
}
