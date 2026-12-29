/*
Provides a resource to create and manage an OSP CWhistle (infrastore) alarm notification route rule.

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_route" "example" {
  name            = "tf-example-route"
  products        = ["cvm"]
  severities      = ["warning", "critical"]
  send_firing     = true
  send_resolved   = true
  repeat_interval = "1h"

  channels {
    name  = "email"
    value = "email"
  }
}
```

# Import

Infrastore route can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_route.example 123
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_route", CNDescription{
		TerraformTypeCN: "云哨通知规则",
		DescriptionCN:   "提供 OSP 云哨（infrastore）告警通知规则（路由）资源，用于创建、更新及删除通知规则（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":              "通知规则名称",
			"products":          "匹配产品列表",
			"severities":        "匹配告警等级列表",
			"send_firing":       "是否发送告警触发通知",
			"send_resolved":     "是否发送告警恢复通知",
			"repeat_interval":   "重发间隔（静默时间）",
			"flag":              "路由匹配类型标识（0/1 产品+等级，2 指标策略，3 事件策略）",
			"template_group_id": "关联通知模板组 ID",
			"content_tmpl_id":   "关联新版通知内容模板 ID（如 ntpl-xxxxxxxx）",
			"group_interval":    "通知组执行间隔",
			"group_wait":        "通知组等待时间",
			"pid":               "父节点 ID",
			"org_id":            "租户 ID，恒定为 1",
			"channels":          "通知通道列表",
			"users":             "接收用户列表",
			"groups":            "接收用户组列表",
			"strategies":        "关联策略列表",
			"extras":            "扩展通道配置",
			"route_id":          "通知规则 ID",
			"version":           "乐观锁版本",
			"created":           "创建时间",
			"updated":           "更新时间",
		},
	})
}

func resourceTencentCloudOcloudCwhistleRoute() *schema.Resource {
	return wrapOcloudResource(&schema.Resource{
		Create: resourceTencentCloudOcloudCwhistleRouteCreate,
		Read:   resourceTencentCloudOcloudCwhistleRouteRead,
		Update: resourceTencentCloudOcloudCwhistleRouteUpdate,
		Delete: resourceTencentCloudOcloudCwhistleRouteDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm notification route rule.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Notification route name.",
			},
			"products": {
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Matched product names.",
			},
			"severities": {
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Matched alarm severities (or `all`).",
			},
			"send_firing": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Whether to notify on firing alarms.",
			},
			"send_resolved": {
				Type:        schema.TypeBool,
				Required:    true,
				Description: "Whether to notify on resolved alarms.",
			},
			"repeat_interval": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Repeat notification interval, e.g. `1h`.",
			},
			"flag": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     0,
				Description: "Matching flag: 0/1 (product+severity), 2 (metric rule group), 3 (event rule group).",
			},
			"template_group_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Associated notification template group ID.",
			},
			"content_tmpl_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Associated notice content template ID (e.g. `ntpl-xxxxxxxx`).",
			},
			"group_interval": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Group notification interval.",
			},
			"group_wait": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Group notification initial wait duration.",
			},
			"pid": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Parent route ID.",
			},
			"org_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     1,
				Description: "Organization ID (constant `1`).",
			},
			"channels": {
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Description: "Notification channels (email, sms, wecom, callback, etc.).",
				Elem:        infrastoreLabelPairSchema(),
			},
			"users": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Recipient users.",
				Elem:        infrastoreLabelPairSchema(),
			},
			"groups": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Recipient user groups.",
				Elem:        infrastoreLabelPairSchema(),
			},
			"strategies": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Matched rule group strategies.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Rule group ID.",
						},
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Rule group name.",
						},
					},
				},
			},
			"extras": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Extra channel-specific settings.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"channel": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Channel name.",
						},
						"type": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Extra setting type.",
						},
						"values": {
							Type:        schema.TypeList,
							Required:    true,
							Description: "Key-value pairs.",
							Elem:        infrastoreLabelPairSchema(),
						},
					},
				},
			},
			"route_id": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Numeric ID of the route.",
			},
			"version": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Optimistic locking version.",
			},
			"created": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Creation timestamp.",
			},
			"updated": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Last update timestamp.",
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_route", "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm notification route rule (operations gateway `yunapi3` only).")
}

func expandInfrastoreStrategies(raw []interface{}) []*infrastore.StrategyStatus {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.StrategyStatus, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		res = append(res, &infrastore.StrategyStatus{
			Id:   helper.Int64(int64(m["id"].(int))),
			Name: helper.String(m["name"].(string)),
		})
	}
	return res
}

func flattenInfrastoreStrategies(items []*infrastore.StrategyStatus) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Id != nil {
			m["id"] = int(*it.Id)
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		res = append(res, m)
	}
	return res
}

func expandInfrastoreExtras(raw []interface{}) []*infrastore.Extra {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.Extra, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		res = append(res, &infrastore.Extra{
			Channel: helper.String(m["channel"].(string)),
			Type:    helper.String(m["type"].(string)),
			Values:  expandInfrastoreLabelPairs(m["values"].([]interface{})),
		})
	}
	return res
}

func flattenInfrastoreExtras(items []*infrastore.Extra) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Channel != nil {
			m["channel"] = *it.Channel
		}
		if it.Type != nil {
			m["type"] = *it.Type
		}
		if len(it.Values) > 0 {
			m["values"] = flattenInfrastoreLabelPairs(it.Values)
		}
		res = append(res, m)
	}
	return res
}

func buildInfrastoreRouteCommand(d *schema.ResourceData, id int64, version int64) *infrastore.CreateOrUpdateRoute {
	cmd := &infrastore.CreateOrUpdateRoute{
		Id:             helper.Int64(id),
		Version:        helper.Int64(version),
		Name:           helper.String(d.Get("name").(string)),
		SendFiring:     helper.Bool(d.Get("send_firing").(bool)),
		SendResolved:   helper.Bool(d.Get("send_resolved").(bool)),
		RepeatInterval: helper.String(d.Get("repeat_interval").(string)),
		Flag:           helper.Int64(int64(d.Get("flag").(int))),
		OrgId:          helper.Int64(int64(d.Get("org_id").(int))),
		Channels:       expandInfrastoreLabelPairs(d.Get("channels").([]interface{})),
	}
	if v, ok := d.GetOk("products"); ok {
		cmd.Products = helper.InterfacesStringsPoint(v.([]interface{}))
	}
	if v, ok := d.GetOk("severities"); ok {
		cmd.Severities = helper.InterfacesStringsPoint(v.([]interface{}))
	}
	if v, ok := d.GetOk("template_group_id"); ok {
		cmd.TemplateGroupId = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("content_tmpl_id"); ok {
		cmd.ContentTmplId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("group_interval"); ok {
		cmd.GroupInterval = helper.String(v.(string))
	}
	if v, ok := d.GetOk("group_wait"); ok {
		cmd.GroupWait = helper.String(v.(string))
	}
	if v, ok := d.GetOk("pid"); ok {
		cmd.Pid = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("users"); ok {
		cmd.Users = expandInfrastoreLabelPairs(v.([]interface{}))
	}
	if v, ok := d.GetOk("groups"); ok {
		cmd.Groups = expandInfrastoreLabelPairs(v.([]interface{}))
	}
	if v, ok := d.GetOk("strategies"); ok {
		cmd.Strategies = expandInfrastoreStrategies(v.([]interface{}))
	}
	if v, ok := d.GetOk("extras"); ok {
		cmd.Extras = expandInfrastoreExtras(v.([]interface{}))
	}
	return cmd
}

func resourceTencentCloudOcloudCwhistleRouteCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_route.create")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := buildInfrastoreRouteCommand(d, 0, 0)
	created, err := service.CreateRoute(ctx, cmd)
	if err != nil {
		return err
	}
	if created == nil || created.Id == nil {
		return fmt.Errorf("CreateRoute did not return an ID")
	}
	d.SetId(strconv.FormatInt(*created.Id, 10))
	return resourceTencentCloudOcloudCwhistleRouteRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleRouteRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_route.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	route, err := service.DescribeRouteById(ctx, d.Id())
	if err != nil {
		return err
	}
	if route == nil {
		d.SetId("")
		return nil
	}

	if route.Id != nil {
		_ = d.Set("route_id", int(*route.Id))
	}
	if route.Name != nil {
		_ = d.Set("name", *route.Name)
	}
	if route.Products != nil {
		_ = d.Set("products", helper.StringsInterfaces(route.Products))
	}
	if route.Severities != nil {
		_ = d.Set("severities", helper.StringsInterfaces(route.Severities))
	}
	if route.SendFiring != nil {
		_ = d.Set("send_firing", *route.SendFiring)
	}
	if route.SendResolved != nil {
		_ = d.Set("send_resolved", *route.SendResolved)
	}
	if route.RepeatInterval != nil {
		_ = d.Set("repeat_interval", *route.RepeatInterval)
	}
	if route.Flag != nil {
		_ = d.Set("flag", int(*route.Flag))
	}
	if route.TemplateGroupId != nil {
		_ = d.Set("template_group_id", int(*route.TemplateGroupId))
	}
	if route.ContentTmplId != nil {
		_ = d.Set("content_tmpl_id", *route.ContentTmplId)
	}
	if route.GroupInterval != nil {
		_ = d.Set("group_interval", *route.GroupInterval)
	}
	if route.GroupWait != nil {
		_ = d.Set("group_wait", *route.GroupWait)
	}
	if route.Pid != nil {
		_ = d.Set("pid", int(*route.Pid))
	}
	if route.OrgId != nil {
		_ = d.Set("org_id", int(*route.OrgId))
	}
	if route.Version != nil {
		_ = d.Set("version", int(*route.Version))
	}
	if route.Created != nil {
		_ = d.Set("created", *route.Created)
	}
	if route.Updated != nil {
		_ = d.Set("updated", *route.Updated)
	}
	_ = d.Set("channels", flattenInfrastoreLabelPairs(route.Channels))
	_ = d.Set("users", flattenInfrastoreLabelPairs(route.Users))
	_ = d.Set("groups", flattenInfrastoreLabelPairs(route.Groups))
	_ = d.Set("strategies", flattenInfrastoreStrategies(route.Strategies))
	_ = d.Set("extras", flattenInfrastoreExtras(route.Extras))
	return nil
}

func resourceTencentCloudOcloudCwhistleRouteUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_route.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid route id %q: %w", d.Id(), err)
	}

	current, err := service.DescribeRouteById(ctx, d.Id())
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("route %s not found", d.Id())
	}
	var currentVersion int64
	if current.Version != nil {
		currentVersion = *current.Version
	}

	cmd := buildInfrastoreRouteCommand(d, id, currentVersion)
	if _, err := service.UpdateRoute(ctx, d.Id(), cmd); err != nil {
		return err
	}
	return resourceTencentCloudOcloudCwhistleRouteRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleRouteDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_route.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	return service.DeleteRouteById(ctx, d.Id())
}
