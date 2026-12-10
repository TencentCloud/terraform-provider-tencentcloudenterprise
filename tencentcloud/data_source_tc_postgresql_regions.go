/*
Use this data source to query detailed information of postgresql regions.

# Example Usage

```hcl
data "tencentcloudenterprise_postgresql_regions" "regions" {}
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
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_regions", CNDescription{
		TerraformTypeCN: "PostgreSQL 可用地域",
		DescriptionCN:   "提供 PostgreSQL 可用地域数据源，用于查询支持购买 PostgreSQL 实例的地域列表。",
		AttributesCN: map[string]string{
			"region_set":            "地域信息列表",
			"region":                "地域标识",
			"region_name":           "地域名称",
			"region_id":             "地域数字 ID",
			"region_state":          "地域可用状态，AVAILABLE 表示可用，UNAVAILABLE 表示不可用",
			"support_international": "是否支持国际站，0 表示不支持，1 表示支持",
			"result_output_file":    "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlRegions() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlRegionsRead,
		Description: "Use this data source to query detailed information of postgresql regions.",
		Schema: map[string]*schema.Schema{
			"region_set": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of region information.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"region": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Region identifier.",
						},
						"region_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Region name.",
						},
						"region_id": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Region numeric ID.",
						},
						"region_state": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Region availability state. Valid values: `AVAILABLE`, `UNAVAILABLE`.",
						},
						"support_international": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Whether international site is supported. 0: no, 1: yes.",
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

func dataSourceTencentCloudPostgresqlRegionsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_regions.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	var regionSet []*postgresql.RegionInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlRegions(ctx)
		if e != nil {
			return retryError(e)
		}
		regionSet = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(regionSet))
	list := make([]map[string]interface{}, 0, len(regionSet))
	for _, r := range regionSet {
		if r == nil {
			continue
		}
		m := map[string]interface{}{}
		if r.Region != nil {
			m["region"] = *r.Region
			ids = append(ids, *r.Region)
		}
		if r.RegionName != nil {
			m["region_name"] = *r.RegionName
		}
		if r.RegionId != nil {
			m["region_id"] = int(*r.RegionId)
		}
		if r.RegionState != nil {
			m["region_state"] = *r.RegionState
		}
		if r.SupportInternational != nil {
			m["support_international"] = int(*r.SupportInternational)
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("region_set", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
