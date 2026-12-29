---
subcategory: "Ocloud - CWhistle (Monitoring & Alerting)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cwhistle_silence"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cwhistle_silence"
description: |-
  Provides a resource to create and manage an OSP CWhistle (infrastore) alarm silence rule.
---

# tencentcloudenterprise_ocloud_cwhistle_silence

Provides a resource to create and manage an OSP CWhistle (infrastore) alarm silence rule.

## Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_silence" "example" {
  name      = "tf-example-silence"
  product   = "cvm"
  starts_at = "2026-12-29T00:00:00Z"
  ends_at   = "2026-12-29T02:00:00Z"
  comment   = "Maintenance window"
}
```

## Argument Reference

The following arguments are supported:

* `ends_at` - (Required, String) End time in ISO8601 format.
* `name` - (Required, String) Silence rule name.
* `product` - (Required, String) Associated product name.
* `starts_at` - (Required, String) Start time in ISO8601 format.
* `comment` - (Optional, String) Comment.
* `extension` - (Optional, String) Extension JSON string.
* `labels` - (Optional, List) Target rule groups and rules to silence.
* `level` - (Optional, String) Silence level.
* `objects` - (Optional, List) Target object label matchers.
* `org_id` - (Optional, Int) Organization ID (constant `1`).
* `updater` - (Optional, String) Custom updater usernames (comma-separated).

The `group` object supports the following:

* `name` - (Required, String) ID or name key.
* `value` - (Required, String) Display value.

The `labels` object supports the following:

* `group` - (Required, List) Rule group identifier.
* `class` - (Optional, String) Rule classification (e.g. `metric`, `log`).
* `rules` - (Optional, List) Specific rules under the group to silence.

The `objects` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.
* `type` - (Optional, Int) Matcher type: 0(=), 1(!=), 2(=~), 3(!~).

The `rules` object supports the following:

* `name` - (Required, String) ID or name key.
* `value` - (Required, String) Display value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created` - Creation timestamp.
* `effective` - Effective state (`active`, `pending`, `expired`).
* `silence_id` - Numeric ID of the silence rule.
* `updated` - Last update timestamp.
* `version` - Optimistic locking version.

## Import

tencentcloudenterprise_ocloud_cwhistle_silence can be imported using the id, e.g.

```
Infrastore silence can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_silence.example 123
```
```

