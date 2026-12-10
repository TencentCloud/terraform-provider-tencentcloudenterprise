data "tencentcloudenterprise_postgresql_regions" "regions" {}

data "tencentcloudenterprise_postgresql_zones" "zones" {
  storage_type = "CLOUD_TCS"
}

data "tencentcloudenterprise_postgresql_db_versions" "versions" {
  storage_type     = "CLOUD_TCS"
  db_engine        = "postgresql"
  db_major_version = "17"
}

data "tencentcloudenterprise_postgresql_db_instance_classes" "classes" {
  zone             = var.availability_zone
  db_engine        = "postgresql"
  db_major_version = "17"
  storage_type     = "CLOUD_TCS"
}

resource "tencentcloudenterprise_vpc" "foo" {
  name       = "pg-example-vpc"
  cidr_block = "10.0.0.0/16"
}

resource "tencentcloudenterprise_vpc_subnet" "foo" {
  name              = "pg-example-subnet"
  availability_zone = var.availability_zone
  vpc_id            = tencentcloudenterprise_vpc.foo.id
  cidr_block        = "10.0.0.0/24"
  is_multicast      = false
}

resource "tencentcloudenterprise_postgresql_instance" "example" {
  name              = "tf_pg_instance_example"
  availability_zone = var.availability_zone
  charge_type       = "POSTPAID_BY_HOUR"
  vpc_id            = tencentcloudenterprise_vpc.foo.id
  subnet_id         = tencentcloudenterprise_vpc_subnet.foo.id
  db_engine         = "postgresql"
  db_major_version  = "17"
  storage_type      = "CLOUD_TCS"
  root_user         = "root"
  root_password     = "Example@123456"
  charset           = "UTF8"
  project_id        = 0
  memory            = 2
  cpu               = 1
  storage           = 20
}

resource "tencentcloudenterprise_postgresql_account" "example" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.example.id
  user_name      = "tf_user"
  password       = "Example@123456"
  type           = "normal"
  remark         = "tf_test_account"
}

resource "tencentcloudenterprise_postgresql_database" "example" {
  db_instance_id = tencentcloudenterprise_postgresql_instance.example.id
  database_name  = "tf_db"
  database_owner = tencentcloudenterprise_postgresql_account.example.user_name
  encoding       = "UTF8"
}

data "tencentcloudenterprise_postgresql_instances" "id_example" {
  id = tencentcloudenterprise_postgresql_instance.example.id
}
