/*
Use this data source to query detailed information of postgresql default parameters.

# Example Usage

```hcl

	data "tencentcloudenterprise_postgresql_default_parameters" "example" {
	  db_major_version = "15"
	  db_engine        = "postgresql"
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
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_default_parameters", CNDescription{
		TerraformTypeCN: "PostgreSQL 默认参数",
		DescriptionCN:   "提供 PostgreSQL 默认参数数据源，用于查询指定引擎和大版本号的默认参数配置列表。",
		AttributesCN: map[string]string{
			"db_major_version":     "PostgreSQL 大版本号，如 13、14、15",
			"db_engine":            "数据库引擎，如 postgresql、mssql_compatible",
			"param_info_set":       "默认参数信息列表",
			"id":                   "参数 ID",
			"name":                 "参数名称",
			"param_value_type":     "参数值类型",
			"unit":                 "参数单位",
			"default_value":        "参数默认值",
			"current_value":        "参数当前值",
			"max":                  "数值型参数最大值",
			"min":                  "数值型参数最小值",
			"enum_value":           "枚举型参数可选值",
			"param_description_ch": "参数中文说明",
			"param_description_en": "参数英文说明",
			"need_reboot":          "修改后是否需要重启生效",
			"classification_cn":    "参数中文分类",
			"classification_en":    "参数英文分类",
			"spec_related":         "是否与规格相关",
			"advanced":             "是否为重点关注参数",
			"last_modify_time":     "参数最后一次修改时间",
			"standby_related":      "主从同步约束，0 表示无约束，1 表示备机需大于等于主机，2 表示主机需大于等于备机",
			"result_output_file":   "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlDefaultParameters() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlDefaultParametersRead,
		Description: "Use this data source to query detailed information of postgresql default parameters.",
		Schema: map[string]*schema.Schema{
			"db_major_version": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "PostgreSQL major version, such as `13`, `14`, `15`.",
			},
			"db_engine": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Database engine, such as `postgresql`, `mssql_compatible`.",
			},
			"param_info_set": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of default parameter information.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Parameter ID.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Parameter name.",
						},
						"param_value_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Value type of the parameter.",
						},
						"unit": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Unit of the parameter.",
						},
						"default_value": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Default value of the parameter.",
						},
						"current_value": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Current value of the parameter.",
						},
						"max": {
							Type:        schema.TypeFloat,
							Computed:    true,
							Description: "Maximum value for numeric parameter.",
						},
						"min": {
							Type:        schema.TypeFloat,
							Computed:    true,
							Description: "Minimum value for numeric parameter.",
						},
						"enum_value": {
							Type:        schema.TypeSet,
							Computed:    true,
							Description: "Valid values for enum parameter.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"param_description_ch": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Parameter description in Chinese.",
						},
						"param_description_en": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Parameter description in English.",
						},
						"need_reboot": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether instance reboot is required.",
						},
						"classification_cn": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Parameter category in Chinese.",
						},
						"classification_en": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Parameter category in English.",
						},
						"spec_related": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether parameter is specification related.",
						},
						"advanced": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether parameter is an advanced parameter.",
						},
						"last_modify_time": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Last modification time.",
						},
						"standby_related": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Standby constraint flag.",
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

func dataSourceTencentCloudPostgresqlDefaultParametersRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_default_parameters.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	dbEngine := d.Get("db_engine").(string)
	dbMajorVersion := d.Get("db_major_version").(string)

	var paramInfoSet []*postgresql.ParamInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlDefaultParameters(ctx, dbEngine, dbMajorVersion)
		if e != nil {
			return retryError(e)
		}
		paramInfoSet = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(paramInfoSet))
	list := make([]map[string]interface{}, 0, len(paramInfoSet))
	for _, p := range paramInfoSet {
		if p == nil {
			continue
		}
		m := map[string]interface{}{}
		if p.ID != nil {
			m["id"] = int(*p.ID)
		}
		if p.Name != nil {
			m["name"] = *p.Name
			ids = append(ids, *p.Name)
		}
		if p.ParamValueType != nil {
			m["param_value_type"] = *p.ParamValueType
		}
		if p.Unit != nil {
			m["unit"] = *p.Unit
		}
		if p.DefaultValue != nil {
			m["default_value"] = *p.DefaultValue
		}
		if p.CurrentValue != nil {
			m["current_value"] = *p.CurrentValue
		}
		if p.Max != nil {
			m["max"] = *p.Max
		}
		if p.Min != nil {
			m["min"] = *p.Min
		}
		if p.EnumValue != nil {
			m["enum_value"] = helper.StringsInterfaces(p.EnumValue)
		}
		if p.ParamDescriptionCH != nil {
			m["param_description_ch"] = *p.ParamDescriptionCH
		}
		if p.ParamDescriptionEN != nil {
			m["param_description_en"] = *p.ParamDescriptionEN
		}
		if p.NeedReboot != nil {
			m["need_reboot"] = *p.NeedReboot
		}
		if p.ClassificationCN != nil {
			m["classification_cn"] = *p.ClassificationCN
		}
		if p.ClassificationEN != nil {
			m["classification_en"] = *p.ClassificationEN
		}
		if p.SpecRelated != nil {
			m["spec_related"] = *p.SpecRelated
		}
		if p.Advanced != nil {
			m["advanced"] = *p.Advanced
		}
		if p.LastModifyTime != nil {
			m["last_modify_time"] = *p.LastModifyTime
		}
		if p.StandbyRelated != nil {
			m["standby_related"] = int(*p.StandbyRelated)
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("param_info_set", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
