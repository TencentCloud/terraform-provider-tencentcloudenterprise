/*
Use this data source to query detailed information of postgresql db instance classes.

# Example Usage

```hcl

	data "tencentcloudenterprise_postgresql_db_instance_classes" "example" {
	  zone             = "ap-beijing-1"
	  db_engine        = "postgresql"
	  db_major_version = "15"
	  storage_type     = "CLOUD_TCS"
	}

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
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_db_instance_classes", CNDescription{
		TerraformTypeCN: "PostgreSQL 实例规格",
		DescriptionCN:   "提供 PostgreSQL 实例售卖规格数据源，用于查询指定可用区、引擎与大版本下的可购买规格码及配置范围。",
		AttributesCN: map[string]string{
			"zone":               "可用区标识",
			"db_engine":          "数据库引擎，如 postgresql、mssql_compatible",
			"db_major_version":   "数据库大版本号，如 15",
			"storage_type":       "存储类型，默认 CLOUD_TCS",
			"class_type":         "规格类型",
			"instance_category":  "实例种类，如 normal、cloudbase",
			"class_info_set":     "规格信息列表",
			"spec_code":          "售卖规格码",
			"cpu":                "CPU 核数",
			"memory":             "内存大小（GB）",
			"max_storage":        "最大磁盘容量（GB）",
			"min_storage":        "最小磁盘容量（GB）",
			"qps":                "预计 QPS",
			"spec_name":          "规格名称",
			"state":              "售卖状态",
			"result_output_file": "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlDbInstanceClasses() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlDbInstanceClassesRead,
		Description: "Use this data source to query detailed information of postgresql db instance classes.",
		Schema: map[string]*schema.Schema{
			"zone": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Availability zone.",
			},
			"db_engine": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Database engine, such as `postgresql`, `mssql_compatible`.",
			},
			"db_major_version": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "PostgreSQL major version, such as `13`, `14`, `15`.",
			},
			"storage_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     POSTGRESQL_STORAGE_TYPE_CLOUD_TCS,
				Description: "Storage type. Default is `CLOUD_TCS`.",
			},
			"class_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Instance class type.",
			},
			"instance_category": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Instance category, such as `normal` or `cloudbase`.",
			},
			"class_info_set": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of sellable instance specifications.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"spec_code": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specification code.",
						},
						"cpu": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "CPU cores.",
						},
						"memory": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Memory size in GB.",
						},
						"max_storage": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Maximum storage capacity in GB.",
						},
						"min_storage": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Minimum storage capacity in GB.",
						},
						"qps": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Estimated QPS.",
						},
						"spec_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Specification name.",
						},
						"class_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Class type.",
						},
						"state": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Specification sellable state.",
						},
					},
				},
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
		},
	}
}

func dataSourceTencentCloudPostgresqlDbInstanceClassesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_db_instance_classes.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	zone := d.Get("zone").(string)
	dbEngine := d.Get("db_engine").(string)
	dbMajorVersion := d.Get("db_major_version").(string)
	storageType := d.Get("storage_type").(string)
	classType := d.Get("class_type").(string)
	instanceCategory := d.Get("instance_category").(string)

	var classes []*postgresql.ClassInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlClasses(ctx, zone, dbEngine, dbMajorVersion, storageType, classType, instanceCategory)
		if e != nil {
			return retryError(e)
		}
		classes = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(classes))
	list := make([]map[string]interface{}, 0, len(classes))
	for _, c := range classes {
		if c == nil {
			continue
		}
		m := map[string]interface{}{}
		if c.SpecCode != nil {
			m["spec_code"] = *c.SpecCode
			ids = append(ids, *c.SpecCode)
		}
		if c.CPU != nil {
			m["cpu"] = int(*c.CPU)
		}
		if c.Memory != nil {
			m["memory"] = int(*c.Memory)
		}
		if c.MaxStorage != nil {
			m["max_storage"] = int(*c.MaxStorage)
		}
		if c.MinStorage != nil {
			m["min_storage"] = int(*c.MinStorage)
		}
		if c.QPS != nil {
			m["qps"] = int(*c.QPS)
		}
		if c.SpecName != nil {
			m["spec_name"] = *c.SpecName
		}
		if c.ClassType != nil {
			m["class_type"] = *c.ClassType
		}
		if c.State != nil {
			m["state"] = int(*c.State)
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("class_info_set", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
