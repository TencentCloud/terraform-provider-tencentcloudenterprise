/*
Provides a resource to create a postgresql database.

~> **NOTE:** On TCE cloud-disk PostgreSQL instances (`CLOUD_TCS`), the `DeleteDatabase` API is currently unsupported by the backend (`云盘版当前不支持此操作`). When destroying this resource returns that unsupported error, Terraform logs a warning and removes the database resource from state cleanly.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_database" "example" {
	  db_instance_id = "postgres-xxxxxxxx"
	  database_name  = "tf_db"
	  database_owner = "root"
	  encoding       = "UTF8"
	  collate        = "C"
	  ctype          = "C"
	}

```

# Import

PostgreSQL database can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_database.example postgres-xxxxxxxx#tf_db
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strings"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_database", CNDescription{
		TerraformTypeCN: "PostgreSQL 数据库",
		DescriptionCN:   "提供 PostgreSQL 数据库资源，用于在实例中创建、修改属主及删除逻辑数据库。",
		AttributesCN: map[string]string{
			"db_instance_id": "PostgreSQL 实例 ID",
			"database_name":  "数据库名称",
			"database_owner": "数据库所有者账号",
			"encoding":       "数据库字符编码，如 UTF8",
			"collate":        "数据库排序规则",
			"ctype":          "数据库字符分类规则",
		},
	})
}

func resourceTencentCloudPostgresqlDatabase() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlDatabaseCreate,
		Read:   resourceTencentCloudPostgresqlDatabaseRead,
		Update: resourceTencentCloudPostgresqlDatabaseUpdate,
		Delete: resourceTencentCloudPostgresqlDatabaseDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create a postgresql database.",
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Instance ID.",
			},
			"database_name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Database name.",
			},
			"database_owner": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Owner of the database.",
			},
			"encoding": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Database character encoding, e.g. `UTF8`.",
			},
			"collate": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Database collation rule, e.g. `C` or `en_US.utf8`.",
			},
			"ctype": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Database character classification rule, e.g. `C` or `en_US.utf8`.",
			},
		},
	}
}

func resourceTencentCloudPostgresqlDatabaseCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_database.create")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	instanceId := d.Get("db_instance_id").(string)
	dbName := d.Get("database_name").(string)

	request := postgresql.NewCreateDatabaseRequest()
	request.DBInstanceId = &instanceId
	request.DatabaseName = &dbName
	request.DatabaseOwner = helper.String(d.Get("database_owner").(string))
	if v, ok := d.GetOk("encoding"); ok {
		request.Encoding = helper.String(v.(string))
	}
	if v, ok := d.GetOk("collate"); ok {
		request.Collate = helper.String(v.(string))
	}
	if v, ok := d.GetOk("ctype"); ok {
		request.Ctype = helper.String(v.(string))
	}

	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.CreatePostgresqlDatabase(ctx, request); e != nil {
			return retryError(e)
		}
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(strings.Join([]string{instanceId, dbName}, FILED_SP))
	return resourceTencentCloudPostgresqlDatabaseRead(d, meta)
}

func resourceTencentCloudPostgresqlDatabaseRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_database.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql database id: %s", d.Id())
	}
	instanceId, dbName := parts[0], parts[1]

	var db *postgresql.Database
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDatabaseById(ctx, instanceId, dbName)
		if e != nil {
			return retryError(e)
		}
		db = res
		return nil
	})
	if err != nil {
		return err
	}

	if db == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("db_instance_id", instanceId)
	if db.DatabaseName != nil {
		_ = d.Set("database_name", *db.DatabaseName)
	}
	if db.DatabaseOwner != nil {
		_ = d.Set("database_owner", *db.DatabaseOwner)
	}
	if db.Encoding != nil {
		_ = d.Set("encoding", *db.Encoding)
	}
	if db.Collate != nil {
		_ = d.Set("collate", *db.Collate)
	}
	if db.Ctype != nil {
		_ = d.Set("ctype", *db.Ctype)
	}

	return nil
}

func resourceTencentCloudPostgresqlDatabaseUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_database.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql database id: %s", d.Id())
	}
	instanceId, dbName := parts[0], parts[1]

	if d.HasChange("database_owner") {
		owner := d.Get("database_owner").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlDatabaseOwner(ctx, instanceId, dbName, owner); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudPostgresqlDatabaseRead(d, meta)
}

func resourceTencentCloudPostgresqlDatabaseDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_database.delete")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	parts := strings.Split(d.Id(), FILED_SP)
	if len(parts) != 2 {
		return fmt.Errorf("invalid postgresql database id: %s", d.Id())
	}
	instanceId, dbName := parts[0], parts[1]

	return resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.DeletePostgresqlDatabase(ctx, instanceId, dbName); e != nil {
			if strings.Contains(e.Error(), "不支持此操作") {
				// Best-effort owner handoff to a superuser so dependent postgresql_account resources can be destroyed cleanly.
				if accounts, ae := service.DescribePostgresqlAccounts(ctx, instanceId); ae == nil {
					curOwner := d.Get("database_owner").(string)
					for _, acc := range accounts {
						if acc != nil && acc.UserName != nil && acc.UserType != nil && *acc.UserType == "rdsSuper" && *acc.UserName != curOwner {
							_ = service.ModifyPostgresqlDatabaseOwner(ctx, instanceId, dbName, *acc.UserName)
							break
						}
					}
				}
				log.Printf("[WARN]%s DeleteDatabase(%s, %s) unsupported on cloud-disk edition (%v); removing from Terraform state only\n", logId, instanceId, dbName, e)
				return nil
			}
			return retryError(e)
		}
		return nil
	})
}
