/*
Use this data source to query detailed information of OSP CWhistle (infrastore) notification routes.

# Example Usage

```hcl
data "tencentcloudenterprise_ocloud_cwhistle_routes" "example" {
  product = "cvm"
}
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_routes", CNDescription{
		TerraformTypeCN: "云哨通知规则列表",
		DescriptionCN:   "查询 OSP 云哨（infrastore）告警通知规则（路由）列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":              "通知规则名称",
			"product":           "归属产品",
			"template_group_id": "关联通知模板组 ID",
			"is_regex":          "是否启用正则匹配",
			"total_count":       "匹配总数",
			"routes":            "通知规则列表",
		},
	})
}

func dataSourceTencentCloudOcloudCwhistleRoutes() *schema.Resource {
	return wrapOcloudDataSource(&schema.Resource{
		Read:        dataSourceTencentCloudOcloudCwhistleRoutesRead,
		Description: "Use this data source to query OSP CWhistle (infrastore) notification routes.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by route name.",
			},
			"product": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter by product name.",
			},
			"template_group_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Filter by associated notification template group ID.",
			},
			"is_regex": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Whether to match name using regex (`true` or `false`).",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of matching routes.",
			},
			"routes": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching notification routes.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"route_id":          {Type: schema.TypeInt, Computed: true, Description: "Route ID."},
						"name":              {Type: schema.TypeString, Computed: true, Description: "Route name."},
						"products":          {Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Matched products."},
						"severities":        {Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Matched severities."},
						"send_firing":       {Type: schema.TypeBool, Computed: true, Description: "Notify on firing."},
						"send_resolved":     {Type: schema.TypeBool, Computed: true, Description: "Notify on resolved."},
						"repeat_interval":   {Type: schema.TypeString, Computed: true, Description: "Repeat interval."},
						"template_group_id": {Type: schema.TypeInt, Computed: true, Description: "Notification template group ID."},
						"content_tmpl_id":   {Type: schema.TypeString, Computed: true, Description: "Notice content template ID."},
						"flag":              {Type: schema.TypeInt, Computed: true, Description: "Matching flag."},
						"version":           {Type: schema.TypeInt, Computed: true, Description: "Version."},
						"created":           {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
						"updated":           {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
					},
				},
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_routes", "Use this data source to query OSP CWhistle (infrastore) notification routes (operations gateway `yunapi3` only).")
}

func dataSourceTencentCloudOcloudCwhistleRoutesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cwhistle_routes.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	params := &infrastore.SearchRoutes{
		Offset: helper.Int64(0),
		Limit:  helper.Int64(100),
	}
	if v, ok := d.GetOk("name"); ok {
		params.Name = helper.String(v.(string))
	}
	if v, ok := d.GetOk("product"); ok {
		params.Product = helper.String(v.(string))
	}
	if v, ok := d.GetOk("template_group_id"); ok {
		params.TemplateGroupId = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("is_regex"); ok {
		params.IsRegex = helper.String(v.(string))
	}

	items, total, err := service.DescribeRoutesByFilter(ctx, params)
	if err != nil {
		return err
	}

	nameFilter := strings.TrimSpace(d.Get("name").(string))
	isRegex := d.Get("is_regex").(string)

	ids := make([]string, 0, len(items))
	list := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		if nameFilter != "" {
			if it.Name == nil {
				continue
			}
			if isRegex != "" && isRegex != "false" && isRegex != "0" {
				if !strings.Contains(*it.Name, nameFilter) {
					continue
				}
			} else if *it.Name != nameFilter {
				continue
			}
		}
		m := map[string]interface{}{}
		if it.Id != nil {
			m["route_id"] = int(*it.Id)
			ids = append(ids, fmt.Sprintf("%d", *it.Id))
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Products != nil {
			m["products"] = helper.StringsInterfaces(it.Products)
		}
		if it.Severities != nil {
			m["severities"] = helper.StringsInterfaces(it.Severities)
		}
		if it.SendFiring != nil {
			m["send_firing"] = *it.SendFiring
		}
		if it.SendResolved != nil {
			m["send_resolved"] = *it.SendResolved
		}
		if it.RepeatInterval != nil {
			m["repeat_interval"] = *it.RepeatInterval
		}
		if it.TemplateGroupId != nil {
			m["template_group_id"] = int(*it.TemplateGroupId)
		}
		if it.ContentTmplId != nil {
			m["content_tmpl_id"] = *it.ContentTmplId
		}
		if it.Flag != nil {
			m["flag"] = int(*it.Flag)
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
	if nameFilter != "" {
		_ = d.Set("total_count", len(list))
	} else {
		_ = d.Set("total_count", int(total))
	}
	return d.Set("routes", list)
}
