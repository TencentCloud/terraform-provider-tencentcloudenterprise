/*
Provides a resource to create a postgresql security group config.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_security_group_config" "example" {
	  db_instance_id        = "postgres-xxxxxxxx"
	  security_group_id_set = ["sg-xxxxxxxx"]
	}

```

# Import

PostgreSQL security group config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_security_group_config.example postgres-xxxxxxxx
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
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_security_group_config", CNDescription{
		TerraformTypeCN: "PostgreSQL 安全组配置",
		DescriptionCN:   "提供 PostgreSQL 实例安全组配置资源，用于绑定和更新实例关联的安全组列表。",
		AttributesCN: map[string]string{
			"db_instance_id":        "PostgreSQL 实例 ID",
			"security_group_id_set": "安全组 ID 集合",
		},
	})
}

func resourceTencentCloudPostgresqlSecurityGroupConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlSecurityGroupConfigCreate,
		Read:   resourceTencentCloudPostgresqlSecurityGroupConfigRead,
		Update: resourceTencentCloudPostgresqlSecurityGroupConfigUpdate,
		Delete: resourceTencentCloudPostgresqlSecurityGroupConfigDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql security group config.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"security_group_id_set": {
				Type:        schema.TypeSet,
				Required:    true,
				Description: "List of security group IDs.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceTencentCloudPostgresqlSecurityGroupConfigCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_security_group_config.create")()
	defer inconsistentCheck(d, meta)()

	d.SetId(d.Get("db_instance_id").(string))
	return resourceTencentCloudPostgresqlSecurityGroupConfigUpdate(d, meta)
}

func resourceTencentCloudPostgresqlSecurityGroupConfigRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_security_group_config.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	var sgs []*postgresql.SecurityGroup
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlInstanceSecurityGroups(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		sgs = res
		return nil
	})
	if err != nil {
		return err
	}

	if len(sgs) == 0 {
		// Check whether instance still exists
		_, has, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
		if e != nil {
			return e
		}
		if !has {
			d.SetId("")
			return nil
		}
	}

	sgIDs := make([]string, 0, len(sgs))
	for _, sg := range sgs {
		if sg != nil && sg.SecurityGroupId != nil {
			sgIDs = append(sgIDs, *sg.SecurityGroupId)
		}
	}
	_ = d.Set("db_instance_id", instanceId)
	_ = d.Set("security_group_id_set", sgIDs)
	return nil
}

func resourceTencentCloudPostgresqlSecurityGroupConfigUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_security_group_config.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	if d.HasChange("security_group_id_set") || d.IsNewResource() {
		sgIDs := helper.InterfacesStringsPoint(d.Get("security_group_id_set").(*schema.Set).List())
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceSecurityGroups(ctx, instanceId, sgIDs); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudPostgresqlSecurityGroupConfigRead(d, meta)
}

func resourceTencentCloudPostgresqlSecurityGroupConfigDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_security_group_config.delete")()
	defer inconsistentCheck(d, meta)()

	return nil
}
