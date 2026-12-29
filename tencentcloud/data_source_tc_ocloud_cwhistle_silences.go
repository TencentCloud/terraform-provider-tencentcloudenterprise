/*
Use this data source to query detailed information of OSP CWhistle (infrastore) alarm silences.

# Example Usage

```hcl
data "tencentcloudenterprise_ocloud_cwhistle_silences" "example" {
  product = "cvm"
}
```
*/
package tencentcloud

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_silences", CNDescription{
		TerraformTypeCN: "云哨（CWhistle）告警屏蔽列表",
		DescriptionCN:   "查询 OSP 云哨（infrastore）告警屏蔽规则列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"silence_id":  "屏蔽规则 ID",
			"name":        "屏蔽规则名称",
			"product":     "归属产品",
			"effective":   "生效状态（active/pending/expired）",
			"level":       "屏蔽级别",
			"is_regex":    "是否启用正则匹配",
			"total_count": "匹配总数",
			"silences":    "屏蔽规则列表",
		},
	})
}

func dataSourceTencentCloudOcloudCwhistleSilences() *schema.Resource {
	return wrapOcloudDataSource(&schema.Resource{
		Read:        dataSourceTencentCloudOcloudCwhistleSilencesRead,
		Description: "Use this data source to query OSP CWhistle (infrastore) alarm silences.",
		Schema: map[string]*schema.Schema{
			"silence_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Filter by silence ID.",
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by silence name.",
			},
			"product": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by product name.",
			},
			"effective": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by effective state (`active`, `pending`, `expired`).",
			},
			"level": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by silence level.",
			},
			"is_regex": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Whether to match name using regex (`true` or `false`).",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of matching silences.",
			},
			"silences": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching silences.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"silence_id": {Type: schema.TypeInt, Computed: true, Description: "Silence ID."},
						"name":       {Type: schema.TypeString, Computed: true, Description: "Silence name."},
						"product":    {Type: schema.TypeString, Computed: true, Description: "Associated product."},
						"level":      {Type: schema.TypeString, Computed: true, Description: "Silence level."},
						"starts_at":  {Type: schema.TypeString, Computed: true, Description: "Start time."},
						"ends_at":    {Type: schema.TypeString, Computed: true, Description: "End time."},
						"effective":  {Type: schema.TypeString, Computed: true, Description: "Effective state."},
						"comment":    {Type: schema.TypeString, Computed: true, Description: "Comment."},
						"version":    {Type: schema.TypeInt, Computed: true, Description: "Version."},
						"created":    {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
						"updated":    {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
					},
				},
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_silences", "Use this data source to query OSP CWhistle (infrastore) alarm silences (operations gateway `yunapi3` only).")
}

func dataSourceTencentCloudOcloudCwhistleSilencesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cwhistle_silences.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	params := &infrastore.SearchSilences{
		Offset: helper.Int64(0),
		Limit:  helper.Int64(100),
	}
	if v, ok := d.GetOk("silence_id"); ok {
		params.Id = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("name"); ok {
		params.Name = helper.String(v.(string))
	}
	if v, ok := d.GetOk("product"); ok {
		params.Product = helper.String(v.(string))
	}
	if v, ok := d.GetOk("effective"); ok {
		params.Effective = helper.String(v.(string))
	}
	if v, ok := d.GetOk("level"); ok {
		params.Level = helper.String(v.(string))
	}
	if v, ok := d.GetOk("is_regex"); ok {
		params.IsRegex = helper.String(v.(string))
	}

	items, total, err := service.DescribeSilencesByFilter(ctx, params)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(items))
	list := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Id != nil {
			m["silence_id"] = int(*it.Id)
			ids = append(ids, fmt.Sprintf("%d", *it.Id))
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Product != nil {
			m["product"] = *it.Product
		}
		if it.Level != nil {
			m["level"] = *it.Level
		}
		if it.StartsAt != nil {
			m["starts_at"] = *it.StartsAt
		}
		if it.EndsAt != nil {
			m["ends_at"] = *it.EndsAt
		}
		if it.Effective != nil {
			m["effective"] = *it.Effective
		}
		if it.Comment != nil {
			m["comment"] = *it.Comment
		}
		if it.Version != nil {
			m["version"] = int(*it.Version)
		}
		if it.Created != nil {
			m["created"] = *it.Created
		}
		if it.Updated != nil {
			m["updated"] = *it.Updated
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("total_count", int(total))
	return d.Set("silences", list)
}
