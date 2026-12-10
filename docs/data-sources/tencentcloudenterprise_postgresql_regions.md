---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_regions"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_regions"
description: |-
  Use this data source to query detailed information of postgresql regions.
---

# tencentcloudenterprise_postgresql_regions

Use this data source to query detailed information of postgresql regions.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_regions" "regions" {}
```

## Argument Reference

The following arguments are supported:

* `result_output_file` - (Optional, String) Used to save results.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `region_set` - List of region information.
  * `region_id` - Region numeric ID.
  * `region_name` - Region name.
  * `region_state` - Region availability state. Valid values: `AVAILABLE`, `UNAVAILABLE`.
  * `region` - Region identifier.
  * `support_international` - Whether international site is supported. 0: no, 1: yes.

