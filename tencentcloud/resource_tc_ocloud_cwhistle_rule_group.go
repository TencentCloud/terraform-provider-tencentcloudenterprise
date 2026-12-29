/*
Provides a resource to create and manage an OSP CWhistle (infrastore) alarm rule group.

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_rule_group" "example" {
  name     = "tf-example-rule-group"
  interval = "1m"
  product  = "cvm"
  enable   = "true"
  type     = "alert"
  comment  = "Managed by Terraform"

  rules {
    name     = "high_cpu"
    type     = "alert"
    for      = "5m"
    expr     = "cpu_usage > 80"
    severity = "warning"
    desc     = "CPU usage exceeds 80%"
  }
}
```

# Import

Infrastore rule group can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_rule_group.example 123
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_rule_group", CNDescription{
		TerraformTypeCN: "云哨（CWhistle）告警策略",
		DescriptionCN:   "提供 OSP 云哨（infrastore）告警策略资源，用于创建、更新、启停及删除告警策略（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":          "策略名称",
			"interval":      "评估间隔，如 1m",
			"product":       "归属产品",
			"enable":        "是否启用（true/false）",
			"comment":       "备注",
			"group_type":    "策略类型（0 告警策略，1 自定义事件生成策略）",
			"event_name":    "自定义事件名称",
			"type":          "策略类型（alert/record）",
			"template_id":   "关联策略模板 ID",
			"extension":     "扩展字段 JSON",
			"show_patterns": "对象匹配格式",
			"namespace":     "命名空间",
			"org_id":        "租户 ID，恒定为 1",
			"objects":       "告警对象匹配条件列表",
			"labels":        "标签列表",
			"rules":         "告警规则列表",
			"rule_group_id": "告警策略 ID",
			"version":       "乐观锁版本",
			"created":       "创建时间",
			"updated":       "更新时间",
			"uuid":          "UUID",
		},
	})
}

func infrastoreMatcherSchema() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      0,
				ValidateFunc: validation.IntInSlice([]int{0, 1, 2, 3}),
				Description:  "Matcher type: 0(=), 1(!=), 2(=~), 3(!~).",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Label name.",
			},
			"value": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Label value.",
			},
		},
	}
}

func infrastoreLabelPairSchema() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Label name.",
			},
			"value": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Label value.",
			},
		},
	}
}

func infrastoreRuleSchema() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Rule name.",
			},
			"type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "alert",
				ValidateFunc: validation.StringInSlice([]string{"alert", "record"}, false),
				Description:  "Rule type: `alert` or `record`.",
			},
			"for": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Duration threshold, e.g. `5m`.",
			},
			"expr": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "PromQL/rule expression.",
			},
			"severity": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Alarm severity level.",
			},
			"desc": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Rule description.",
			},
			"comment": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Rule comment.",
			},
			"expr_act": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Comparison operator (`>`, `>=`, `<`, `<=`, `=`, `!=`).",
			},
			"expr_val": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Threshold value.",
			},
			"labels": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Custom labels.",
				Elem:        infrastoreLabelPairSchema(),
			},
			"annotation": {
				Type:        schema.TypeSet,
				Optional:    true,
				Computed:    true,
				Description: "Custom alarm annotations.",
				Elem:        infrastoreLabelPairSchema(),
			},
			"expr_array": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Structured expression elements.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name":       {Type: schema.TypeString, Optional: true, Description: "Metric name."},
						"val":        {Type: schema.TypeString, Optional: true, Description: "Expression value."},
						"op":         {Type: schema.TypeString, Optional: true, Description: "Operator."},
						"aggr_func":  {Type: schema.TypeString, Optional: true, Description: "Aggregation function."},
						"func":       {Type: schema.TypeString, Optional: true, Description: "Function."},
						"range":      {Type: schema.TypeString, Optional: true, Description: "Time range."},
						"offset":     {Type: schema.TypeString, Optional: true, Description: "Time offset."},
						"next_rel":   {Type: schema.TypeString, Optional: true, Description: "Next logical operator."},
						"unit":       {Type: schema.TypeString, Optional: true, Description: "Unit."},
						"thresh":     {Type: schema.TypeString, Optional: true, Description: "Threshold direction (`up`/`down`)."},
						"scene_type": {Type: schema.TypeString, Required: true, Description: "Scene type."},
					},
				},
			},
		},
	}
}

func resourceTencentCloudOcloudCwhistleRuleGroup() *schema.Resource {
	return wrapOcloudResource(&schema.Resource{
		Create: resourceTencentCloudOcloudCwhistleRuleGroupCreate,
		Read:   resourceTencentCloudOcloudCwhistleRuleGroupRead,
		Update: resourceTencentCloudOcloudCwhistleRuleGroupUpdate,
		Delete: resourceTencentCloudOcloudCwhistleRuleGroupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm rule group.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Rule group name (unique within org).",
			},
			"interval": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Evaluation interval, e.g. `1m`.",
			},
			"product": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Associated product name.",
			},
			"enable": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "true",
				ValidateFunc: validation.StringInSlice([]string{"true", "false"}, false),
				Description:  "Whether the rule group is enabled (`true` or `false`).",
			},
			"comment": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Comment.",
			},
			"group_type": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     0,
				Description: "Rule group type: 0 (alarm policy, default), 1 (custom event rule).",
			},
			"event_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Custom event name when `group_type` is 1.",
			},
			"type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "alert",
				ValidateFunc: validation.StringInSlice([]string{"alert", "record"}, false),
				Description:  "Policy type: `alert` or `record`.",
			},
			"template_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Associated rule group template ID.",
			},
			"extension": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Extension JSON string.",
			},
			"show_patterns": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Object match pattern (`labelSelect`/`showPattern`).",
			},
			"namespace": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Namespace (defaults to `name`).",
			},
			"org_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     1,
				Description: "Organization ID (constant `1`).",
			},
			"objects": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Target object label matchers.",
				Elem:        infrastoreMatcherSchema(),
			},
			"labels": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "Group labels.",
				Elem:        infrastoreLabelPairSchema(),
			},
			"rules": {
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Description: "Alarm rule definitions.",
				Elem:        infrastoreRuleSchema(),
			},
			"rule_group_id": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Numeric ID of the rule group.",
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
			"uuid": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Rule group UUID.",
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_rule_group", "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm rule group (operations gateway `yunapi3` only).")
}

func expandInfrastoreMatchers(raw []interface{}) []*infrastore.Matcher {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.Matcher, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		res = append(res, &infrastore.Matcher{
			Type:  helper.Int64(int64(m["type"].(int))),
			Name:  helper.String(m["name"].(string)),
			Value: helper.String(m["value"].(string)),
		})
	}
	return res
}

func flattenInfrastoreMatchers(items []*infrastore.Matcher) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Type != nil {
			m["type"] = int(*it.Type)
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Value != nil {
			m["value"] = *it.Value
		}
		res = append(res, m)
	}
	return res
}

func expandInfrastoreLabelPairs(raw []interface{}) []*infrastore.LabelPair {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.LabelPair, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		res = append(res, &infrastore.LabelPair{
			Name:  helper.String(m["name"].(string)),
			Value: helper.String(m["value"].(string)),
		})
	}
	return res
}

func flattenInfrastoreLabelPairs(items []*infrastore.LabelPair) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Value != nil {
			m["value"] = *it.Value
		}
		res = append(res, m)
	}
	return res
}

func expandInfrastoreRules(raw []interface{}) []*infrastore.Rule {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.Rule, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		r := &infrastore.Rule{
			Name: helper.String(m["name"].(string)),
			Type: helper.String(m["type"].(string)),
			Expr: helper.String(m["expr"].(string)),
		}
		if v, ok := m["for"].(string); ok && v != "" {
			r.For = helper.String(v)
		}
		if v, ok := m["severity"].(string); ok && v != "" {
			r.Severity = helper.String(v)
		}
		if v, ok := m["desc"].(string); ok && v != "" {
			r.Desc = helper.String(v)
		}
		if v, ok := m["comment"].(string); ok && v != "" {
			r.Comment = helper.String(v)
		}
		if v, ok := m["expr_act"].(string); ok && v != "" {
			r.ExprAct = helper.String(v)
		}
		if v, ok := m["expr_val"].(string); ok && v != "" {
			r.ExprVal = helper.String(v)
		}
		if v, ok := m["labels"].(*schema.Set); ok && v.Len() > 0 {
			r.Labels = expandInfrastoreLabelPairs(v.List())
		}
		if v, ok := m["annotation"].(*schema.Set); ok && v.Len() > 0 {
			r.Annotation = expandInfrastoreLabelPairs(v.List())
		}
		if v, ok := m["expr_array"].([]interface{}); ok && len(v) > 0 {
			exprs := make([]*infrastore.Expr, 0, len(v))
			for _, ei := range v {
				em := ei.(map[string]interface{})
				ex := &infrastore.Expr{
					SceneType: helper.String(em["scene_type"].(string)),
				}
				if s, ok := em["name"].(string); ok && s != "" {
					ex.Name = helper.String(s)
				}
				if s, ok := em["val"].(string); ok && s != "" {
					ex.Val = helper.String(s)
				}
				if s, ok := em["op"].(string); ok && s != "" {
					ex.Op = helper.String(s)
				}
				if s, ok := em["aggr_func"].(string); ok && s != "" {
					ex.AggrFunc = helper.String(s)
				}
				if s, ok := em["func"].(string); ok && s != "" {
					ex.Func = helper.String(s)
				}
				if s, ok := em["range"].(string); ok && s != "" {
					ex.Range = helper.String(s)
				}
				if s, ok := em["offset"].(string); ok && s != "" {
					ex.Offset = helper.String(s)
				}
				if s, ok := em["next_rel"].(string); ok && s != "" {
					ex.NextRel = helper.String(s)
				}
				if s, ok := em["unit"].(string); ok && s != "" {
					ex.Unit = helper.String(s)
				}
				if s, ok := em["thresh"].(string); ok && s != "" {
					ex.Thresh = helper.String(s)
				}
				exprs = append(exprs, ex)
			}
			r.ExprArray = exprs
		}
		res = append(res, r)
	}
	return res
}

func flattenInfrastoreRulesWithPrev(items []*infrastore.Rule, prev []interface{}) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for i, it := range items {
		if it == nil {
			continue
		}
		var prevMap map[string]interface{}
		if i < len(prev) {
			prevMap, _ = prev[i].(map[string]interface{})
		}
		m := map[string]interface{}{}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Type != nil && *it.Type != "" {
			m["type"] = *it.Type
		} else if prevMap != nil {
			m["type"] = prevMap["type"]
		}
		if it.For != nil {
			m["for"] = *it.For
		}
		if it.Expr != nil {
			m["expr"] = *it.Expr
		}
		if it.Severity != nil && *it.Severity != "" {
			m["severity"] = *it.Severity
		} else if prevMap != nil {
			if pv, ok := prevMap["severity"].(string); ok && pv != "" {
				m["severity"] = pv
			}
		}
		if it.Desc != nil && *it.Desc != "" {
			m["desc"] = *it.Desc
		} else if prevMap != nil {
			if pv, ok := prevMap["desc"].(string); ok && pv != "" {
				m["desc"] = pv
			}
		}
		if it.Comment != nil {
			m["comment"] = *it.Comment
		}
		if it.ExprAct != nil {
			m["expr_act"] = *it.ExprAct
		}
		if it.ExprVal != nil {
			m["expr_val"] = *it.ExprVal
		}
		if len(it.Labels) > 0 {
			m["labels"] = flattenInfrastoreLabelPairs(it.Labels)
		}
		if len(it.Annotation) > 0 {
			m["annotation"] = flattenInfrastoreLabelPairs(it.Annotation)
		}
		if len(it.ExprArray) > 0 {
			exprs := make([]map[string]interface{}, 0, len(it.ExprArray))
			for _, ex := range it.ExprArray {
				if ex == nil {
					continue
				}
				em := map[string]interface{}{}
				if ex.Name != nil {
					em["name"] = *ex.Name
				}
				if ex.Val != nil {
					em["val"] = *ex.Val
				}
				if ex.Op != nil {
					em["op"] = *ex.Op
				}
				if ex.AggrFunc != nil {
					em["aggr_func"] = *ex.AggrFunc
				}
				if ex.Func != nil {
					em["func"] = *ex.Func
				}
				if ex.Range != nil {
					em["range"] = *ex.Range
				}
				if ex.Offset != nil {
					em["offset"] = *ex.Offset
				}
				if ex.NextRel != nil {
					em["next_rel"] = *ex.NextRel
				}
				if ex.Unit != nil {
					em["unit"] = *ex.Unit
				}
				if ex.Thresh != nil {
					em["thresh"] = *ex.Thresh
				}
				if ex.SceneType != nil {
					em["scene_type"] = *ex.SceneType
				}
				exprs = append(exprs, em)
			}
			m["expr_array"] = exprs
		}
		res = append(res, m)
	}
	return res
}

func flattenInfrastoreRules(items []*infrastore.Rule) []map[string]interface{} {
	return flattenInfrastoreRulesWithPrev(items, nil)
}

func buildInfrastoreRuleGroupCommand(d *schema.ResourceData, id int64, version int64) *infrastore.CreateOrUpdateRuleGroup {
	cmd := &infrastore.CreateOrUpdateRuleGroup{
		Id:        helper.Int64(id),
		Version:   helper.Int64(version),
		Name:      helper.String(d.Get("name").(string)),
		Interval:  helper.String(d.Get("interval").(string)),
		Product:   helper.String(d.Get("product").(string)),
		Enable:    helper.String(d.Get("enable").(string)),
		GroupType: helper.Int64(int64(d.Get("group_type").(int))),
		Type:      helper.String(d.Get("type").(string)),
		OrgId:     helper.Int64(int64(d.Get("org_id").(int))),
		Rules:     expandInfrastoreRules(d.Get("rules").([]interface{})),
	}
	if v, ok := d.GetOk("comment"); ok {
		cmd.Comment = helper.String(v.(string))
	}
	if v, ok := d.GetOk("event_name"); ok {
		cmd.EventName = helper.String(v.(string))
	}
	if v, ok := d.GetOk("template_id"); ok {
		cmd.TemplateId = helper.Int64(int64(v.(int)))
	}
	if v, ok := d.GetOk("extension"); ok {
		cmd.Extension = helper.String(v.(string))
	}
	if v, ok := d.GetOk("show_patterns"); ok {
		cmd.ShowPatterns = helper.String(v.(string))
	}
	if v, ok := d.GetOk("namespace"); ok {
		cmd.Namespace = helper.String(v.(string))
	}
	if v, ok := d.GetOk("objects"); ok {
		cmd.Objects = expandInfrastoreMatchers(v.([]interface{}))
	}
	if v, ok := d.GetOk("labels"); ok {
		cmd.Labels = expandInfrastoreLabelPairs(v.(*schema.Set).List())
	}
	return cmd
}

func resourceTencentCloudOcloudCwhistleRuleGroupCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_rule_group.create")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := buildInfrastoreRuleGroupCommand(d, 0, 0)
	created, err := service.CreateOrUpdateRuleGroup(ctx, cmd)
	if err != nil {
		return err
	}
	if created == nil || created.Id == nil {
		return fmt.Errorf("CreateOrUpdateRuleGroup did not return an ID")
	}
	d.SetId(strconv.FormatInt(*created.Id, 10))
	return resourceTencentCloudOcloudCwhistleRuleGroupRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleRuleGroupRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_rule_group.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	rg, err := service.DescribeRuleGroupById(ctx, d.Id())
	if err != nil {
		return err
	}
	if rg == nil {
		d.SetId("")
		return nil
	}

	if rg.Id != nil {
		_ = d.Set("rule_group_id", int(*rg.Id))
	}
	if rg.Name != nil {
		_ = d.Set("name", *rg.Name)
	}
	if rg.Interval != nil {
		_ = d.Set("interval", *rg.Interval)
	}
	if rg.Product != nil && *rg.Product != "" {
		_ = d.Set("product", *rg.Product)
	}
	if rg.Enable != nil {
		_ = d.Set("enable", *rg.Enable)
	}
	if rg.Comment != nil {
		_ = d.Set("comment", *rg.Comment)
	}
	if rg.GroupType != nil {
		_ = d.Set("group_type", int(*rg.GroupType))
	}
	if rg.EventName != nil {
		_ = d.Set("event_name", *rg.EventName)
	}
	if rg.Type != nil && *rg.Type != "" {
		_ = d.Set("type", *rg.Type)
	}
	if rg.TemplateId != nil {
		_ = d.Set("template_id", int(*rg.TemplateId))
	}
	if rg.Extension != nil {
		_ = d.Set("extension", *rg.Extension)
	}
	if rg.ShowPatterns != nil {
		_ = d.Set("show_patterns", *rg.ShowPatterns)
	}
	if rg.Namespace != nil {
		_ = d.Set("namespace", *rg.Namespace)
	}
	if rg.OrgId != nil {
		_ = d.Set("org_id", int(*rg.OrgId))
	}
	if rg.Version != nil {
		_ = d.Set("version", int(*rg.Version))
	}
	if rg.Created != nil {
		_ = d.Set("created", *rg.Created)
	}
	if rg.Updated != nil {
		_ = d.Set("updated", *rg.Updated)
	}
	if rg.UUID != nil {
		_ = d.Set("uuid", *rg.UUID)
	}
	_ = d.Set("objects", flattenInfrastoreMatchers(rg.Objects))
	_ = d.Set("labels", flattenInfrastoreLabelPairs(rg.Labels))
	prevRules, _ := d.Get("rules").([]interface{})
	_ = d.Set("rules", flattenInfrastoreRulesWithPrev(rg.Rules, prevRules))
	return nil
}

func resourceTencentCloudOcloudCwhistleRuleGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_rule_group.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid rule group id %q: %w", d.Id(), err)
	}

	current, err := service.DescribeRuleGroupById(ctx, d.Id())
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("rule group %s not found", d.Id())
	}
	var currentVersion int64
	if current.Version != nil {
		currentVersion = *current.Version
	}

	cmd := buildInfrastoreRuleGroupCommand(d, id, currentVersion)
	if _, err := service.CreateOrUpdateRuleGroup(ctx, cmd); err != nil {
		return err
	}
	return resourceTencentCloudOcloudCwhistleRuleGroupRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleRuleGroupDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_rule_group.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	return service.DeleteRuleGroupById(ctx, d.Id())
}
