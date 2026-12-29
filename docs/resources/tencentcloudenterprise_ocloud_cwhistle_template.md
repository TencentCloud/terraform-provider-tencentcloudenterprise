---
subcategory: "Ocloud - CWhistle (Monitoring & Alerting)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cwhistle_template"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cwhistle_template"
description: |-
  Provides a resource to create and manage an OSP CWhistle (infrastore) alarm policy template (`InfraTemplate`).
---

# tencentcloudenterprise_ocloud_cwhistle_template

Provides a resource to create and manage an OSP CWhistle (infrastore) alarm policy template (`InfraTemplate`).

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `content` - (Required, String) Template content in JSON format.
* `name` - (Required, String) Template name.
* `product` - (Required, String) Product name.
* `biz_type` - (Optional, String) Business type: `metric`, `log`, or `event`.
* `extension` - (Optional, String) Extension JSON string.
* `is_deployed` - (Optional, String) Whether the template is deployed.
* `is_handled` - (Optional, String) Whether the template is handled.
* `module` - (Optional, String) Module name.
* `show_name` - (Optional, String) Display name.
* `source_type` - (Optional, String) Template source: `preset`, `preset_cr`, or `custom`.
* `template_type` - (Optional, String) Template type, e.g. `metric_rule_group` or `log_rule_group`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created` - Creation timestamp.
* `resolved_content` - Full JSON content returned by the server (including auto-populated defaults).
* `template_id` - Numeric ID of the template.
* `updated` - Last update timestamp.
* `version` - Optimistic locking version.

## Import

tencentcloudenterprise_ocloud_cwhistle_template can be imported using the id, e.g.

```
Infrastore template can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_template.example 123
```
```

