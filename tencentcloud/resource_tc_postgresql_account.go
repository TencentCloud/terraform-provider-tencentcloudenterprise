/*
Provides a resource to create a postgresql account.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_account" "example" {
	  db_instance_id = "postgres-xxxxxxxx"
	  user_name      = "tf_user"
	  password       = "Example@123456"
	  type           = "normal"
	  remark         = "tf test account"
	}

```

# Import

PostgreSQL account can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_account.example postgres-xxxxxxxx#tf_user
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strings"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_account", CNDescription{
		TerraformTypeCN: "PostgreSQL 数据库账号",
		DescriptionCN:   "提供 PostgreSQL 数据库账号资源，用于管理实例中的普通账号或超级账号。",
		AttributesCN: map[string]string{
			"db_instance_id": "PostgreSQL 实例 ID",
			"user_name":      "数据库账号用户名",
			"password":       "数据库账号密码",
			"type":           "账号类型，支持 normal 和 tencentDBSuper",
			"remark":         "账号备注",
			"lock_status":    "账号锁定状态，true 表示锁定，false 表示解锁",
			"open_cam":       "是否开启 CAM 验证",
		},
	})
}

func resourceTencentCloudPostgresqlAccount() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlAccountCreate,
		Read:   resourceTencentCloudPostgresqlAccountRead,
		Update: resourceTencentCloudPostgresqlAccountUpdate,
		Delete: resourceTencentCloudPostgresqlAccountDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql account.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"user_name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Account username.",
			},
			"password": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				Description: "Account password.",
			},
			"type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_ACCOUNT_TYPE),
				Description:  "Account type. Valid values: `normal`, `tencentDBSuper`.",
			},
			"remark": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Account remark.",
			},
			"lock_status": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Whether to lock the account. `true`: locked, `false`: unlocked.",
			},
			"open_cam": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Description: "Whether CAM authentication is enabled.",
			},
		},
	}
}

func resourceTencentCloudPostgresqlAccountCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_account.create")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	instanceId := d.Get("db_instance_id").(string)
	userName := d.Get("user_name").(string)

	request := postgresql.NewCreateAccountRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName
	request.Password = helper.String(d.Get("password").(string))
	request.Type = helper.String(d.Get("type").(string))
	if v, ok := d.GetOk("remark"); ok {
		request.Remark = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("open_cam"); ok {
		request.OpenCam = helper.Bool(v.(bool))
	}

	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.CreatePostgresqlAccount(ctx, request); e != nil {
			return retryError(e)
		}
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(strings.Join([]string{instanceId, userName}, FILED_SP))

	if v, ok := d.GetOkExists("lock_status"); ok && v.(bool) {
		err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.LockPostgresqlAccount(ctx, instanceId, userName); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudPostgresqlAccountRead(d, meta)
}

func resourceTencentCloudPostgresqlAccountRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_account.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql account id: %s", d.Id())
	}
	instanceId, userName := parts[0], parts[1]

	var account *postgresql.AccountInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		acc, e := service.DescribePostgresqlAccountById(ctx, instanceId, userName)
		if e != nil {
			return retryError(e)
		}
		account = acc
		return nil
	})
	if err != nil {
		return err
	}

	if account == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("db_instance_id", instanceId)
	if account.UserName != nil {
		_ = d.Set("user_name", *account.UserName)
	}
	if account.UserType != nil {
		_ = d.Set("type", *account.UserType)
	}
	if account.Remark != nil {
		_ = d.Set("remark", *account.Remark)
	}
	if account.OpenCam != nil {
		_ = d.Set("open_cam", *account.OpenCam)
	}
	if account.Status != nil {
		// Status 3 indicates locked in PostgreSQL account metadata; 1/2 indicates active
		_ = d.Set("lock_status", *account.Status == 3)
	}

	return nil
}

func resourceTencentCloudPostgresqlAccountUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_account.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql account id: %s", d.Id())
	}
	instanceId, userName := parts[0], parts[1]

	if d.HasChange("password") {
		pwd := d.Get("password").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ResetPostgresqlAccountPassword(ctx, instanceId, userName, pwd); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("remark") {
		remark := d.Get("remark").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlAccountRemark(ctx, instanceId, userName, remark); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("lock_status") {
		lockStatus := d.Get("lock_status").(bool)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			var e error
			if lockStatus {
				e = service.LockPostgresqlAccount(ctx, instanceId, userName)
			} else {
				e = service.UnlockPostgresqlAccount(ctx, instanceId, userName)
			}
			if e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudPostgresqlAccountRead(d, meta)
}

func resourceTencentCloudPostgresqlAccountDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_account.delete")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql account id: %s", d.Id())
	}
	instanceId, userName := parts[0], parts[1]

	return resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.DeletePostgresqlAccount(ctx, instanceId, userName); e != nil {
			return retryError(e)
		}
		return nil
	})
}
