---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_default_parameters"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_default_parameters"
description: |-
  Use this data source to query detailed information of postgresql default parameters.
---

# tencentcloudenterprise_postgresql_default_parameters

Use this data source to query detailed information of postgresql default parameters.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_default_parameters" "example" {
  db_major_version = "15"
  db_engine        = "postgresql"
}
```

## Argument Reference

The following arguments are supported:

* `db_engine` - (Required, String) Database engine, such as `postgresql`, `mssql_compatible`.
* `db_major_version` - (Required, String) PostgreSQL major version, such as `13`, `14`, `15`.
* `result_output_file` - (Optional, String) Used to save results.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `param_info_set` - List of default parameter information.
  * `advanced` - Whether parameter is an advanced parameter.
  * `classification_cn` - Parameter category in Chinese.
  * `classification_en` - Parameter category in English.
  * `current_value` - Current value of the parameter.
  * `default_value` - Default value of the parameter.
  * `enum_value` - Valid values for enum parameter.
  * `id` - Parameter ID.
  * `last_modify_time` - Last modification time.
  * `max` - Maximum value for numeric parameter.
  * `min` - Minimum value for numeric parameter.
  * `name` - Parameter name.
  * `need_reboot` - Whether instance reboot is required.
  * `param_description_ch` - Parameter description in Chinese.
  * `param_description_en` - Parameter description in English.
  * `param_value_type` - Value type of the parameter.
  * `spec_related` - Whether parameter is specification related.
  * `standby_related` - Standby constraint flag.
  * `unit` - Unit of the parameter.

