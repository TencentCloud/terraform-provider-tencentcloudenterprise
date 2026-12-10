---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_zones"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_zones"
description: |-
  Use this data source to query detailed information of postgresql zones.
---

# tencentcloudenterprise_postgresql_zones

Use this data source to query detailed information of postgresql zones.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_zones" "zones" {}
```

## Argument Reference

The following arguments are supported:

* `result_output_file` - (Optional, String) Used to save results.
* `storage_type` - (Optional, String) Storage type, such as `CLOUD_TCS`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `zone_set` - List of zone information.
  * `standby_zone_set` - Available standby zones.
  * `zone_id` - Zone numeric ID.
  * `zone_name` - Zone name.
  * `zone_state` - Zone availability state. Valid values: `AVAILABLE`, `UNAVAILABLE`.
  * `zone_support_ipv6` - Whether IPv6 is supported in this zone. 0: no, 1: yes.
  * `zone` - Zone identifier.

