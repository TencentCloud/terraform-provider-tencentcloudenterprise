/*
Use this data source to query detailed information of postgresql db versions.

# Example Usage

```hcl

	data "tencentcloudenterprise_postgresql_db_versions" "example" {
	  storage_type = "CLOUD_TCS"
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
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_db_versions", CNDescription{
		TerraformTypeCN: "PostgreSQL 数据库版本",
		DescriptionCN:   "提供 PostgreSQL 数据库版本数据源，用于查询当前支持的数据库引擎、大版本、社区版本与内核版本信息。",
		AttributesCN: map[string]string{
			"storage_type":             "存储类型，如 CLOUD_TCS",
			"db_engine":                "按数据库引擎过滤，如 postgresql",
			"db_major_version":         "按大版本号过滤，如 15",
			"version_set":              "版本信息列表",
			"db_version":               "PostgreSQL 社区版本号",
			"db_kernel_version":        "PostgreSQL 内核版本号",
			"supported_feature_names":  "支持的特性名称列表",
			"status":                   "版本状态",
			"available_upgrade_target": "可升级的目标内核版本列表",
			"result_output_file":       "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlDbVersions() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlDbVersionsRead,
		Description: "Use this data source to query detailed information of postgresql db versions.",
		Schema: map[string]*schema.Schema{
			"storage_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Storage type, such as `CLOUD_TCS`.",
			},
			"db_engine": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by database engine, such as `postgresql`, `mssql_compatible`.",
			},
			"db_major_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by major version, such as `15`.",
			},
			"version_set": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of supported database versions.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"db_engine": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Database engine.",
						},
						"db_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Community version.",
						},
						"db_major_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Major version.",
						},
						"db_kernel_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Kernel version.",
						},
						"supported_feature_names": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Supported feature names.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Version status.",
						},
						"available_upgrade_target": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Available kernel upgrade targets.",
							Elem:        &schema.Schema{Type: schema.TypeString},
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

func dataSourceTencentCloudPostgresqlDbVersionsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_db_versions.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	storageType := d.Get("storage_type").(string)
	engineFilter := d.Get("db_engine").(string)
	majorFilter := d.Get("db_major_version").(string)

	var versionSet []*postgresql.Version
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDBVersions(ctx, storageType)
		if e != nil {
			return retryError(e)
		}
		versionSet = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(versionSet))
	list := make([]map[string]interface{}, 0, len(versionSet))
	for _, v := range versionSet {
		if v == nil {
			continue
		}
		if engineFilter != "" && (v.DBEngine == nil || *v.DBEngine != engineFilter) {
			continue
		}
		if majorFilter != "" && (v.DBMajorVersion == nil || *v.DBMajorVersion != majorFilter) {
			continue
		}
		m := map[string]interface{}{}
		if v.DBEngine != nil {
			m["db_engine"] = *v.DBEngine
		}
		if v.DBVersion != nil {
			m["db_version"] = *v.DBVersion
		}
		if v.DBMajorVersion != nil {
			m["db_major_version"] = *v.DBMajorVersion
		}
		if v.DBKernelVersion != nil {
			m["db_kernel_version"] = *v.DBKernelVersion
			ids = append(ids, *v.DBKernelVersion)
		}
		if v.SupportedFeatureNames != nil {
			m["supported_feature_names"] = helper.StringsInterfaces(v.SupportedFeatureNames)
		}
		if v.Status != nil {
			m["status"] = *v.Status
		}
		if v.AvailableUpgradeTarget != nil {
			m["available_upgrade_target"] = helper.StringsInterfaces(v.AvailableUpgradeTarget)
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("version_set", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
