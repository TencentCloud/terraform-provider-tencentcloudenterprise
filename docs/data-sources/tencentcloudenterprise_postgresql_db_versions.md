---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_db_versions"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_db_versions"
description: |-
  Use this data source to query detailed information of postgresql db versions.
---

# tencentcloudenterprise_postgresql_db_versions

Use this data source to query detailed information of postgresql db versions.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_db_versions" "example" {
  storage_type = "CLOUD_TCS"
}
```

## Argument Reference

The following arguments are supported:

* `db_engine` - (Optional, String) Filter by database engine, such as `postgresql`, `mssql_compatible`.
* `db_major_version` - (Optional, String) Filter by major version, such as `15`.
* `result_output_file` - (Optional, String) Used to save results.
* `storage_type` - (Optional, String) Storage type, such as `CLOUD_TCS`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `version_set` - List of supported database versions.
  * `available_upgrade_target` - Available kernel upgrade targets.
  * `db_engine` - Database engine.
  * `db_kernel_version` - Kernel version.
  * `db_major_version` - Major version.
  * `db_version` - Community version.
  * `status` - Version status.
  * `supported_feature_names` - Supported feature names.

