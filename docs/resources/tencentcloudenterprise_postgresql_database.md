---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_database"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_database"
description: |-
  Provides a resource to create a postgresql database.
---

# tencentcloudenterprise_postgresql_database

Provides a resource to create a postgresql database.

~> **NOTE:** On TCE cloud-disk PostgreSQL instances (`CLOUD_TCS`), the `DeleteDatabase` API is currently unsupported by the backend (`云盘版当前不支持此操作`). When destroying this resource returns that unsupported error, Terraform logs a warning and removes the database resource from state cleanly.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_database" "example" {
  db_instance_id = "postgres-xxxxxxxx"
  database_name  = "tf_db"
  database_owner = "root"
  encoding       = "UTF8"
  collate        = "C"
  ctype          = "C"
}
```

## Argument Reference

The following arguments are supported:

* `database_name` - (Required, String, ForceNew) Database name.
* `database_owner` - (Required, String) Owner of the database.
* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `collate` - (Optional, String, ForceNew) Database collation rule, e.g. `C` or `en_US.utf8`.
* `ctype` - (Optional, String, ForceNew) Database character classification rule, e.g. `C` or `en_US.utf8`.
* `encoding` - (Optional, String, ForceNew) Database character encoding, e.g. `UTF8`.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_database can be imported using the id, e.g.

```
PostgreSQL database can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_database.example postgres-xxxxxxxx#tf_db
```
```

