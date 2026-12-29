/*
Use this data source to query detailed information of OSP CWhistle (infrastore) alarm rule groups.

# Example Usage

```hcl
data "tencentcloudenterprise_ocloud_cwhistle_rule_groups" "example" {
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
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_rule_groups", CNDescription{
		TerraformTypeCN: "云哨（CWhistle）告警策略列表",
		DescriptionCN:   "查询 OSP 云哨（infrastore）告警策略列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"rule_group_id": "告警策略 ID",
			"name":          "策略名称",
			"product":       "归属产品",
			"enable":        "是否启用（true/false）",
			"type":          "策略类型（alert/record）",
			"group_type":    "策略分类（0 告警策略，1 自定义事件）",
			"is_regex":      "是否启用正则匹配",
			"total_count":   "匹配总数",
			"rule_groups":   "告警策略列表",
		},
	})
}

func dataSourceTencentCloudOcloudCwhistleRuleGroups() *schema.Resource {
	return wrapOcloudDataSource(&schema.Resource{
		Read:        dataSourceTencentCloudOcloudCwhistleRuleGroupsRead,
		Description: "Use this data source to query OSP CWhistle (infrastore) alarm rule groups.",
		Schema: map[string]*schema.Schema{
			"rule_group_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Filter by rule group ID.",
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by rule group name.",
			},
			"product": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by product name.",
			},
			"enable": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by enable state (`true` or `false`).",
			},
			"type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by type (`alert` or `record`).",
			},
			"group_type": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Filter by group type (0 alarm policy, 1 custom event).",
			},
			"is_regex": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Whether to match name using regex (`true` or `false`).",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of matching rule groups.",
			},
			"rule_groups": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching rule groups.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"rule_group_id": {Type: schema.TypeInt, Computed: true, Description: "Rule group ID."},
						"name":          {Type: schema.TypeString, Computed: true, Description: "Rule group name."},
						"interval":      {Type: schema.TypeString, Computed: true, Description: "Evaluation interval."},
						"product":       {Type: schema.TypeString, Computed: true, Description: "Associated product."},
						"enable":        {Type: schema.TypeString, Computed: true, Description: "Enable state."},
						"comment":       {Type: schema.TypeString, Computed: true, Description: "Comment."},
						"type":          {Type: schema.TypeString, Computed: true, Description: "Policy type."},
						"group_type":    {Type: schema.TypeInt, Computed: true, Description: "Group type."},
						"version":       {Type: schema.TypeInt, Computed: true, Description: "Version."},
						"created":       {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
						"updated":       {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
						"uuid":          {Type: schema.TypeString, Computed: true, Description: "UUID."},
					},
				},
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_rule_groups", "Use this data source to query OSP CWhistle (infrastore) alarm rule groups (operations gateway `yunapi3` only).")
}

func dataSourceTencentCloudOcloudCwhistleRuleGroupsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cwhistle_rule_groups.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	params := &infrastore.SearchRuleGroups{
		Offset: helper.Int64(0),
		Limit:  helper.Int64(100),
	}
	if v, ok := d.GetOk("rule_group_id"); ok {
		params.Id = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("name"); ok {
		params.Name = helper.String(v.(string))
	}
	if v, ok := d.GetOk("product"); ok {
		params.Product = helper.String(v.(string))
	}
	if v, ok := d.GetOk("enable"); ok {
		params.Enable = helper.String(v.(string))
	}
	if v, ok := d.GetOk("type"); ok {
		params.Type = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("group_type"); ok {
		if _, set := d.GetOk("group_type"); set {
			params.GroupType = helper.Int64(int64(v.(int)))
		}
	}
	if v, ok := d.GetOk("is_regex"); ok {
		params.IsRegex = helper.String(v.(string))
	}

	items, total, err := service.DescribeRuleGroupsByFilter(ctx, params)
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
			m["rule_group_id"] = int(*it.Id)
			ids = append(ids, fmt.Sprintf("%d", *it.Id))
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Interval != nil {
			m["interval"] = *it.Interval
		}
		if it.Product != nil {
			m["product"] = *it.Product
		}
		if it.Enable != nil {
			m["enable"] = *it.Enable
		}
		if it.Comment != nil {
			m["comment"] = *it.Comment
		}
		if it.Type != nil {
			m["type"] = *it.Type
		}
		if it.GroupType != nil {
			m["group_type"] = int(*it.GroupType)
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
		if it.UUID != nil {
			m["uuid"] = *it.UUID
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("total_count", int(total))
	return d.Set("rule_groups", list)
}
