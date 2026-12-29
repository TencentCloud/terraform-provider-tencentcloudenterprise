---
subcategory: "Ocloud - CWhistle (Monitoring & Alerting)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cwhistle_rule_group"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cwhistle_rule_group"
description: |-
  Provides a resource to create and manage an OSP CWhistle (infrastore) alarm rule group.
---

# tencentcloudenterprise_ocloud_cwhistle_rule_group

Provides a resource to create and manage an OSP CWhistle (infrastore) alarm rule group.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `interval` - (Required, String) Evaluation interval, e.g. `1m`.
* `name` - (Required, String) Rule group name (unique within org).
* `product` - (Required, String) Associated product name.
* `rules` - (Required, List) Alarm rule definitions.
* `comment` - (Optional, String) Comment.
* `enable` - (Optional, String) Whether the rule group is enabled (`true` or `false`).
* `event_name` - (Optional, String) Custom event name when `group_type` is 1.
* `extension` - (Optional, String) Extension JSON string.
* `group_type` - (Optional, Int) Rule group type: 0 (alarm policy, default), 1 (custom event rule).
* `labels` - (Optional, Set) Group labels.
* `namespace` - (Optional, String) Namespace (defaults to `name`).
* `objects` - (Optional, List) Target object label matchers.
* `org_id` - (Optional, Int) Organization ID (constant `1`).
* `show_patterns` - (Optional, String) Object match pattern (`labelSelect`/`showPattern`).
* `template_id` - (Optional, Int) Associated rule group template ID.
* `type` - (Optional, String) Policy type: `alert` or `record`.

The `annotation` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

The `expr_array` object supports the following:

* `scene_type` - (Required, String) Scene type.
* `aggr_func` - (Optional, String) Aggregation function.
* `func` - (Optional, String) Function.
* `name` - (Optional, String) Metric name.
* `next_rel` - (Optional, String) Next logical operator.
* `offset` - (Optional, String) Time offset.
* `op` - (Optional, String) Operator.
* `range` - (Optional, String) Time range.
* `thresh` - (Optional, String) Threshold direction (`up`/`down`).
* `unit` - (Optional, String) Unit.
* `val` - (Optional, String) Expression value.

The `labels` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

The `objects` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.
* `type` - (Optional, Int) Matcher type: 0(=), 1(!=), 2(=~), 3(!~).

The `rules` object supports the following:

* `expr` - (Required, String) PromQL/rule expression.
* `name` - (Required, String) Rule name.
* `annotation` - (Optional, Set) Custom alarm annotations.
* `comment` - (Optional, String) Rule comment.
* `desc` - (Optional, String) Rule description.
* `expr_act` - (Optional, String) Comparison operator (`>`, `>=`, `<`, `<=`, `=`, `!=`).
* `expr_array` - (Optional, List) Structured expression elements.
* `expr_val` - (Optional, String) Threshold value.
* `for` - (Optional, String) Duration threshold, e.g. `5m`.
* `labels` - (Optional, Set) Custom labels.
* `severity` - (Optional, String) Alarm severity level.
* `type` - (Optional, String) Rule type: `alert` or `record`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created` - Creation timestamp.
* `rule_group_id` - Numeric ID of the rule group.
* `updated` - Last update timestamp.
* `uuid` - Rule group UUID.
* `version` - Optimistic locking version.

## Import

tencentcloudenterprise_ocloud_cwhistle_rule_group can be imported using the id, e.g.

```
Infrastore rule group can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_rule_group.example 123
```
```

