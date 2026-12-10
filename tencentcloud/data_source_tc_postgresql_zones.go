/*
Use this data source to query detailed information of postgresql zones.

# Example Usage

```hcl
data "tencentcloudenterprise_postgresql_zones" "zones" {}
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
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_zones", CNDescription{
		TerraformTypeCN: "PostgreSQL 可用区",
		DescriptionCN:   "提供 PostgreSQL 可用区数据源，用于查询支持购买 PostgreSQL 实例的可用区列表。",
		AttributesCN: map[string]string{
			"storage_type":       "存储类型，如 CLOUD_TCS",
			"zone_set":           "可用区信息列表",
			"zone":               "可用区标识",
			"zone_name":          "可用区名称",
			"zone_id":            "可用区数字 ID",
			"zone_state":         "可用区状态，AVAILABLE 表示可用，UNAVAILABLE 表示不可用",
			"zone_support_ipv6":  "可用区是否支持 IPv6，0 表示不支持，1 表示支持",
			"standby_zone_set":   "备节点可用区列表",
			"result_output_file": "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlZones() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlZonesRead,
		Description: "Use this data source to query detailed information of postgresql zones.",
		Schema: map[string]*schema.Schema{
			"storage_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Storage type, such as `CLOUD_TCS`.",
			},
			"zone_set": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of zone information.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"zone": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Zone identifier.",
						},
						"zone_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Zone name.",
						},
						"zone_id": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Zone numeric ID.",
						},
						"zone_state": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Zone availability state. Valid values: `AVAILABLE`, `UNAVAILABLE`.",
						},
						"zone_support_ipv6": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Whether IPv6 is supported in this zone. 0: no, 1: yes.",
						},
						"standby_zone_set": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Available standby zones.",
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

func dataSourceTencentCloudPostgresqlZonesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_zones.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	storageType := d.Get("storage_type").(string)

	var zoneSet []*postgresql.ZoneInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlZones(ctx, storageType)
		if e != nil {
			return retryError(e)
		}
		zoneSet = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(zoneSet))
	list := make([]map[string]interface{}, 0, len(zoneSet))
	for _, z := range zoneSet {
		if z == nil {
			continue
		}
		m := map[string]interface{}{}
		if z.Zone != nil {
			m["zone"] = *z.Zone
			ids = append(ids, *z.Zone)
		}
		if z.ZoneName != nil {
			m["zone_name"] = *z.ZoneName
		}
		if z.ZoneId != nil {
			m["zone_id"] = int(*z.ZoneId)
		}
		if z.ZoneState != nil {
			m["zone_state"] = *z.ZoneState
		}
		if z.ZoneSupportIpv6 != nil {
			m["zone_support_ipv6"] = int(*z.ZoneSupportIpv6)
		}
		if z.StandbyZoneSet != nil {
			m["standby_zone_set"] = helper.StringsInterfaces(z.StandbyZoneSet)
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("zone_set", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
