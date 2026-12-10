---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_db_instance_classes"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_db_instance_classes"
description: |-
  Use this data source to query detailed information of postgresql db instance classes.
---

# tencentcloudenterprise_postgresql_db_instance_classes

Use this data source to query detailed information of postgresql db instance classes.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_db_instance_classes" "example" {
  zone             = "ap-beijing-1"
  db_engine        = "postgresql"
  db_major_version = "15"
  storage_type     = "CLOUD_TCS"
}
```

## Argument Reference

The following arguments are supported:

* `db_engine` - (Required, String) Database engine, such as `postgresql`, `mssql_compatible`.
* `db_major_version` - (Required, String) PostgreSQL major version, such as `13`, `14`, `15`.
* `zone` - (Required, String) Availability zone.
* `class_type` - (Optional, String) Instance class type.
* `instance_category` - (Optional, String) Instance category, such as `normal` or `cloudbase`.
* `result_output_file` - (Optional, String) Used to save results.
* `storage_type` - (Optional, String) Storage type. Default is `CLOUD_TCS`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `class_info_set` - List of sellable instance specifications.
  * `class_type` - Class type.
  * `cpu` - CPU cores.
  * `max_storage` - Maximum storage capacity in GB.
  * `memory` - Memory size in GB.
  * `min_storage` - Minimum storage capacity in GB.
  * `qps` - Estimated QPS.
  * `spec_code` - Specification code.
  * `spec_name` - Specification name.
  * `state` - Specification sellable state.

