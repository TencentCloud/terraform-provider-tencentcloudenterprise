/*
Provides a resource to create and manage an OSP CWhistle (infrastore) alarm policy template (`InfraTemplate`).

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_template" "example" {
  name          = "tf-example-infra-template"
  product       = "cvm"
  module        = "cvm_host"
  biz_type      = "metric"
  template_type = "metric_rule_group"
  source_type   = "custom"
  content = jsonencode({
    Name     = "tf-example-infra-template"
    Interval = "1m"
    Rules    = []
  })
}
```

# Import

Infrastore template can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_template.example 123
```
*/
package tencentcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_template", CNDescription{
		TerraformTypeCN: "云哨模板",
		DescriptionCN:   "提供 OSP 云哨（infrastore）新版告警策略模板资源（CreateOrUpdateInfraTemplate/ListInfraTemplates/DeleteInfraTemplates）（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":          "模板名称",
			"product":       "所属产品",
			"module":        "所属模块",
			"biz_type":      "模板所属业务（metric/log/event）",
			"template_type": "模板类型（metric_rule_group/log_rule_group）",
			"source_type":   "模板来源（preset/preset_cr/custom）",
			"content":       "模板内容 JSON",
			"extension":     "扩展字段 JSON",
			"is_deployed":   "是否已部署",
			"is_handled":    "是否已处理",
			"show_name":     "国际化展示名称",
			"template_id":   "模板数字 ID",
			"version":       "乐观锁版本",
			"created":       "创建时间",
			"updated":       "更新时间",
		},
	})
}

func jsonEqualSuppress(k, old, new string, d *schema.ResourceData) bool {
	var o, n interface{}
	if err := json.Unmarshal([]byte(old), &o); err != nil {
		return old == new
	}
	if err := json.Unmarshal([]byte(new), &n); err != nil {
		return old == new
	}
	return reflect.DeepEqual(o, n)
}

func canonicalizeNameValueSlice(items []interface{}) ([]interface{}, bool) {
	if len(items) == 0 {
		return items, false
	}
	cp := make([]interface{}, 0, len(items))
	for _, it := range items {
		m, ok := it.(map[string]interface{})
		if !ok {
			return items, false
		}
		if _, hasName := m["Name"]; !hasName {
			return items, false
		}
		if _, hasVal := m["Value"]; !hasVal || len(m) != 2 {
			return items, false
		}
		cp = append(cp, m)
	}
	sort.Slice(cp, func(i, j int) bool {
		mi := cp[i].(map[string]interface{})
		mj := cp[j].(map[string]interface{})
		ni, nj := fmt.Sprint(mi["Name"]), fmt.Sprint(mj["Name"])
		if ni != nj {
			return ni < nj
		}
		return fmt.Sprint(mi["Value"]) < fmt.Sprint(mj["Value"])
	})
	return cp, true
}

// jsonSubsetMatch returns true if every key/value in `want` matches `got`,
// ignoring extra server-populated fields and Name/Value slice ordering.
func jsonSubsetMatch(want, got interface{}) bool {
	switch w := want.(type) {
	case map[string]interface{}:
		g, ok := got.(map[string]interface{})
		if !ok {
			return false
		}
		for k, wv := range w {
			gv, exists := g[k]
			if !exists || !jsonSubsetMatch(wv, gv) {
				return false
			}
		}
		return true
	case []interface{}:
		g, ok := got.([]interface{})
		if !ok || len(w) != len(g) {
			return false
		}
		if ws, okW := canonicalizeNameValueSlice(w); okW {
			if gs, okG := canonicalizeNameValueSlice(g); okG {
				w, g = ws, gs
			}
		}
		for i := range w {
			if !jsonSubsetMatch(w[i], g[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(want, got)
	}
}

func resourceTencentCloudOcloudCwhistleTemplate() *schema.Resource {
	return wrapOcloudResource(&schema.Resource{
		Create: resourceTencentCloudOcloudCwhistleTemplateCreate,
		Read:   resourceTencentCloudOcloudCwhistleTemplateRead,
		Update: resourceTencentCloudOcloudCwhistleTemplateUpdate,
		Delete: resourceTencentCloudOcloudCwhistleTemplateDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create and manage an OSP CWhistle (infrastore) template.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Template name.",
			},
			"product": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Product name.",
			},
			"module": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Module name.",
			},
			"biz_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "metric",
				ValidateFunc: validation.StringInSlice([]string{"metric", "log", "event"}, false),
				Description:  "Business type: `metric`, `log`, or `event`.",
			},
			"template_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "metric_rule_group",
				Description: "Template type, e.g. `metric_rule_group` or `log_rule_group`.",
			},
			"source_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "custom",
				ValidateFunc: validation.StringInSlice([]string{"preset", "preset_cr", "custom"}, false),
				Description:  "Template source: `preset`, `preset_cr`, or `custom`.",
			},
			"content": {
				Type:             schema.TypeString,
				Required:         true,
				DiffSuppressFunc: jsonEqualSuppress,
				Description:      "Template content in JSON format.",
			},
			"resolved_content": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Full JSON content returned by the server (including auto-populated defaults).",
			},
			"extension": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Extension JSON string.",
			},
			"is_deployed": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Whether the template is deployed.",
			},
			"is_handled": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Whether the template is handled.",
			},
			"show_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Display name.",
			},
			"template_id": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Numeric ID of the template.",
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
	}, "tencentcloudenterprise_ocloud_cwhistle_template", "Provides a resource to create and manage an OSP CWhistle (infrastore) template (operations gateway `yunapi3` only).")
}

func buildInfrastoreTemplateCommand(d *schema.ResourceData, id int64, version int64) *infrastore.CreateOrUpdateInfraTemplate {
	cmd := &infrastore.CreateOrUpdateInfraTemplate{
		Id:           helper.Int64(id),
		Version:      helper.Int64(version),
		Name:         helper.String(d.Get("name").(string)),
		Product:      helper.String(d.Get("product").(string)),
		BizType:      helper.String(d.Get("biz_type").(string)),
		TemplateType: helper.String(d.Get("template_type").(string)),
		SourceType:   helper.String(d.Get("source_type").(string)),
		Content:      helper.String(d.Get("content").(string)),
	}
	if v, ok := d.GetOk("module"); ok {
		cmd.Module = helper.String(v.(string))
	}
	if v, ok := d.GetOk("extension"); ok {
		cmd.Extension = helper.String(v.(string))
	}
	if v, ok := d.GetOk("is_deployed"); ok {
		cmd.IsDeployed = helper.String(v.(string))
	}
	if v, ok := d.GetOk("is_handled"); ok {
		cmd.IsHandled = helper.String(v.(string))
	}
	if v, ok := d.GetOk("show_name"); ok {
		cmd.ShowName = helper.String(v.(string))
	}
	return cmd
}

func resourceTencentCloudOcloudCwhistleTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_template.create")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := buildInfrastoreTemplateCommand(d, 0, 0)
	created, err := service.CreateOrUpdateInfraTemplate(ctx, cmd)
	if err != nil {
		return err
	}
	if created == nil || created.Id == nil {
		return fmt.Errorf("CreateOrUpdateInfraTemplate did not return an ID")
	}
	d.SetId(strconv.FormatInt(*created.Id, 10))
	return resourceTencentCloudOcloudCwhistleTemplateRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleTemplateRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_template.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	tpl, err := service.DescribeInfraTemplateById(ctx, d.Id())
	if err != nil {
		return err
	}
	if tpl == nil {
		d.SetId("")
		return nil
	}

	if tpl.Id != nil {
		_ = d.Set("template_id", int(*tpl.Id))
	}
	if tpl.Name != nil {
		_ = d.Set("name", *tpl.Name)
	}
	if tpl.Product != nil {
		_ = d.Set("product", *tpl.Product)
	}
	if tpl.Module != nil {
		_ = d.Set("module", *tpl.Module)
	}
	if tpl.BizType != nil {
		_ = d.Set("biz_type", *tpl.BizType)
	}
	if tpl.TemplateType != nil {
		_ = d.Set("template_type", *tpl.TemplateType)
	}
	if tpl.SourceType != nil {
		_ = d.Set("source_type", *tpl.SourceType)
	}
	if tpl.Content != nil {
		_ = d.Set("resolved_content", *tpl.Content)
		prevContent, _ := d.Get("content").(string)
		if prevContent != "" {
			var want, got interface{}
			if json.Unmarshal([]byte(prevContent), &want) == nil && json.Unmarshal([]byte(*tpl.Content), &got) == nil && jsonSubsetMatch(want, got) {
				_ = d.Set("content", prevContent)
			} else {
				_ = d.Set("content", *tpl.Content)
			}
		} else {
			_ = d.Set("content", *tpl.Content)
		}
	}
	if tpl.Extension != nil {
		_ = d.Set("extension", *tpl.Extension)
	}
	if tpl.IsDeployed != nil {
		_ = d.Set("is_deployed", *tpl.IsDeployed)
	}
	if tpl.IsHandled != nil {
		_ = d.Set("is_handled", *tpl.IsHandled)
	}
	if tpl.ShowName != nil {
		_ = d.Set("show_name", *tpl.ShowName)
	}
	if tpl.Version != nil {
		_ = d.Set("version", int(*tpl.Version))
	}
	if tpl.Created != nil {
		_ = d.Set("created", *tpl.Created)
	}
	if tpl.Updated != nil {
		_ = d.Set("updated", *tpl.Updated)
	}
	return nil
}

func resourceTencentCloudOcloudCwhistleTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_template.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid template id %q: %w", d.Id(), err)
	}

	current, err := service.DescribeInfraTemplateById(ctx, d.Id())
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("infrastore template %s not found", d.Id())
	}
	var currentVersion int64
	if current.Version != nil {
		currentVersion = *current.Version
	}

	cmd := buildInfrastoreTemplateCommand(d, id, currentVersion)
	if _, err := service.CreateOrUpdateInfraTemplate(ctx, cmd); err != nil {
		return err
	}
	return resourceTencentCloudOcloudCwhistleTemplateRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_template.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	return service.DeleteInfraTemplateById(ctx, d.Id(), d.Get("template_type").(string))
}
