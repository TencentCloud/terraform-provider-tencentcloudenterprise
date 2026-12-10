---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_parameters"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_parameters"
description: |-
  Provides a resource to configure postgresql instance parameters.
---

# tencentcloudenterprise_postgresql_parameters

Provides a resource to configure postgresql instance parameters.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_parameters" "example" {
  db_instance_id = "postgres-xxxxxxxx"

  param_list {
    name           = "max_connections"
    expected_value = "500"
  }
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `param_list` - (Required, Set) Parameters to modify and their expected values.

The `param_list` object supports the following:

* `expected_value` - (Required, String) Expected parameter value as a string.
* `name` - (Required, String) Parameter name.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `need_restart` - Whether any configured parameter requires instance restart to take effect.

## Import

tencentcloudenterprise_postgresql_parameters can be imported using the id, e.g.

```
PostgreSQL parameters can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_parameters.example postgres-xxxxxxxx
```
```

