---
subcategory: "Ocloud - CWhistle (Monitoring & Alerting)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cwhistle_route"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cwhistle_route"
description: |-
  Provides a resource to create and manage an OSP CWhistle (infrastore) alarm notification route rule.
---

# tencentcloudenterprise_ocloud_cwhistle_route

Provides a resource to create and manage an OSP CWhistle (infrastore) alarm notification route rule.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `channels` - (Required, List) Notification channels (email, sms, wecom, callback, etc.).
* `name` - (Required, String) Notification route name.
* `repeat_interval` - (Required, String) Repeat notification interval, e.g. `1h`.
* `send_firing` - (Required, Bool) Whether to notify on firing alarms.
* `send_resolved` - (Required, Bool) Whether to notify on resolved alarms.
* `content_tmpl_id` - (Optional, String) Associated notice content template ID (e.g. `ntpl-xxxxxxxx`).
* `extras` - (Optional, List) Extra channel-specific settings.
* `flag` - (Optional, Int) Matching flag: 0/1 (product+severity), 2 (metric rule group), 3 (event rule group).
* `group_interval` - (Optional, String) Group notification interval.
* `group_wait` - (Optional, String) Group notification initial wait duration.
* `groups` - (Optional, List) Recipient user groups.
* `org_id` - (Optional, Int) Organization ID (constant `1`).
* `pid` - (Optional, Int) Parent route ID.
* `products` - (Optional, List: [`String`]) Matched product names.
* `severities` - (Optional, List: [`String`]) Matched alarm severities (or `all`).
* `strategies` - (Optional, List) Matched rule group strategies.
* `template_group_id` - (Optional, Int) Associated notification template group ID.
* `users` - (Optional, List) Recipient users.

The `channels` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

The `extras` object supports the following:

* `channel` - (Required, String) Channel name.
* `type` - (Required, String) Extra setting type.
* `values` - (Required, List) Key-value pairs.

The `groups` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

The `strategies` object supports the following:

* `id` - (Required, Int) Rule group ID.
* `name` - (Required, String) Rule group name.

The `users` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

The `values` object supports the following:

* `name` - (Required, String) Label name.
* `value` - (Required, String) Label value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created` - Creation timestamp.
* `route_id` - Numeric ID of the route.
* `updated` - Last update timestamp.
* `version` - Optimistic locking version.

## Import

tencentcloudenterprise_ocloud_cwhistle_route can be imported using the id, e.g.

```
Infrastore route can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_route.example 123
```
```

