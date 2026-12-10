/*
Provides a PostgreSQL instance resource.

# Example Usage

```hcl

	resource "tencentcloudenterprise_postgresql_instance" "example" {
	  name              = "tf-pg-example"
	  availability_zone = "ap-beijing-1"
	  charge_type       = "POSTPAID_BY_HOUR"
	  vpc_id            = "vpc-xxxxxxxx"
	  subnet_id         = "subnet-xxxxxxxx"
	  db_major_version  = "15"
	  db_engine         = "postgresql"
	  storage_type      = "CLOUD_TCS"
	  root_user         = "root"
	  root_password     = "Example@123456"
	  charset           = "UTF8"
	  memory            = 2
	  cpu               = 1
	  storage           = 20
	}

```

# Import

PostgreSQL instance can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance.example postgres-xxxxxxxx
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strings"
	"time"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_postgresql_instance", CNDescription{
		TerraformTypeCN: "PostgreSQL 实例",
		DescriptionCN:   "提供 PostgreSQL 数据库实例资源，用于创建、查询、变配及销毁云数据库 PostgreSQL 实例。",
		AttributesCN: map[string]string{
			"name":                "实例名称",
			"availability_zone":   "可用区",
			"charge_type":         "计费类型，支持 POSTPAID_BY_HOUR 和 PREPAID",
			"period":              "预付费购买时长（月）",
			"auto_renew_flag":     "自动续费标志，0 为不自动续费，1 为自动续费",
			"vpc_id":              "私有网络 VPC ID",
			"subnet_id":           "子网 ID",
			"security_groups":     "安全组 ID 列表",
			"project_id":          "项目 ID",
			"platform_project_id": "TCE 平台项目 ID",
			"db_engine":           "数据库引擎，默认 postgresql",
			"db_major_version":    "数据库大版本号，如 13、14、15",
			"engine_version":      "社区版本号",
			"db_kernel_version":   "内核版本号",
			"spec_code":           "售卖规格码",
			"category":            "实例系列，支持 Basic、HighAvailability、Cluster",
			"storage_type":        "存储类型，TCE 环境固定使用 CLOUD_TCS",
			"memory":              "内存大小（GB）",
			"cpu":                 "CPU 核数",
			"storage":             "磁盘存储大小（GB）",
			"root_user":           "实例根账号名称（不能为 postgres 或以 pg_ 开头）",
			"root_password":       "实例根账号密码",
			"charset":             "数据库字符集，支持 UTF8、LATIN1",
			"sync_mode":           "主备同步方式，支持 Async、Semi-sync",
			"deletion_protection": "是否开启删除保护",
			"need_support_ipv6":   "是否支持 IPv6，0 不支持，1 支持",
			"need_support_tde":    "是否开启 TDE 加密，0 不开启，1 开启",
			"kms_key_id":          "KMS 密钥 ID",
			"kms_region":          "KMS 密钥所在地域",
			"db_node_set":         "实例节点分布信息",
			"tags":                "实例标签",
			"private_access_ip":   "内网访问 IP",
			"private_access_port": "内网访问端口",
			"create_time":         "实例创建时间",
			"uid":                 "实例 UID",
			"db_instance_status":  "实例运行状态",
			"wait_switch":         "变更配置切换时机：0 立即切换，1 指定时间窗口，2 维护时间窗口",
			"switch_start_time":   "指定切换开始时间",
			"switch_end_time":     "指定切换结束时间",
		},
	})
}

func resourceTencentCloudPostgresqlInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudPostgresqlInstanceCreate,
		Read:   resourceTencentCloudPostgresqlInstanceRead,
		Update: resourceTencentCloudPostgresqlInstanceUpdate,
		Delete: resourceTencentCloudPostgresqlInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(15 * time.Minute),
		},
		Description: "Provides a PostgreSQL instance resource.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Name of the postgresql instance.",
			},
			"availability_zone": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Availability zone.",
			},
			"charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      COMMON_PAYTYPE_POSTPAID,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_PAYTYPE),
				Description:  "Pay type of the postgresql instance. Valid values: `POSTPAID_BY_HOUR`, `PREPAID`. Default is `POSTPAID_BY_HOUR`.",
			},
			"period": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     1,
				Description: "Purchase duration in months. For postpaid instances, value is `1`.",
			},
			"auto_renew_flag": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     0,
				Description: "Auto renew flag. `0`: disabled, `1`: enabled.",
			},
			"vpc_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "ID of VPC.",
			},
			"subnet_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "ID of subnet.",
			},
			"security_groups": {
				Type:        schema.TypeSet,
				Optional:    true,
				Computed:    true,
				Description: "Security group IDs.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     0,
				Description: "Project ID, default value is `0`.",
			},
			"platform_project_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "TCE platform project ID.",
			},
			"db_engine": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      POSTGRESQL_DB_ENGINE_POSTGRESQL,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_DB_ENGINE),
				Description:  "Database engine. Valid values: `postgresql`, `mssql_compatible`. Default is `postgresql`.",
			},
			"db_major_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "PostgreSQL major version, such as `13`, `14`, `15`.",
			},
			"engine_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Community version of PostgreSQL.",
			},
			"db_kernel_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "PostgreSQL kernel version. Can be upgraded in-place.",
			},
			"spec_code": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "Sellable specification code. If omitted, it will be resolved automatically via `DescribeClasses` matching `memory` and `cpu`.",
			},
			"category": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_CATEGORY),
				Description:  "Instance category. Valid values: `Basic`, `HighAvailability`, `Cluster`.",
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      POSTGRESQL_STORAGE_TYPE_CLOUD_TCS,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_STORAGE_TYPE),
				Description:  "Instance storage type. In TCE private cloud, only `CLOUD_TCS` is supported.",
			},
			"memory": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Memory size in GB.",
			},
			"cpu": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "CPU core count.",
			},
			"storage": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Storage size in GB (step 10GB).",
			},
			"root_user": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "root",
				ForceNew:    true,
				Description: "Root account username (1-16 chars, cannot be `postgres` or start with `pg_`). Default is `root`.",
			},
			"root_password": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				Description: "Root account password.",
			},
			"charset": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      POSTGRESQL_DB_CHARSET_UTF8,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_DB_CHARSET),
				Description:  "Database charset. Valid values: `UTF8`, `LATIN1`. Default is `UTF8`.",
			},
			"sync_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue(POSTGRESQL_HA_SYNC_MODE),
				Description:  "Master-slave replication mode. Valid values: `Async`, `Semi-sync`.",
			},
			"deletion_protection": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Whether deletion protection is enabled.",
			},
			"need_support_ipv6": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Description: "Whether to support IPv6. `0`: no, `1`: yes.",
			},
			"need_support_tde": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Description: "Whether to enable TDE encryption. `0`: no, `1`: yes.",
			},
			"kms_key_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "KMS key ID for TDE.",
			},
			"kms_region": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "KMS region for TDE.",
			},
			"db_node_set": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Node deployment configuration.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"role": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Node role, such as `Primary` or `Standby`.",
						},
						"zone": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Availability zone of the node.",
						},
						"dedicated_cluster_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Dedicated cluster ID.",
						},
					},
				},
			},
			"wait_switch": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     POSTGRESQL_KERNEL_UPGRADE_IMMEDIATELY,
				Description: "Switch mode when upgrading spec or kernel version: `0` (immediately), `1` (specified time), `2` (maintain window).",
			},
			"switch_start_time": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Switch window start time (HH:MM:SS) when `wait_switch` is `1`.",
			},
			"switch_end_time": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Switch window end time (HH:MM:SS) when `wait_switch` is `1`.",
			},
			"tags": {
				Type:        schema.TypeMap,
				Optional:    true,
				Description: "Tags of the postgresql instance.",
			},
			"private_access_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Private access IP.",
			},
			"private_access_port": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Private access port.",
			},
			"create_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Creation time.",
			},
			"uid": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Instance UID.",
			},
			"db_instance_status": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Instance status.",
			},
		},
	}
}

func resolvePostgresqlMajorVersion(d *schema.ResourceData) string {
	if v, ok := d.GetOk("db_major_version"); ok && v.(string) != "" {
		return v.(string)
	}
	if v, ok := d.GetOk("engine_version"); ok && v.(string) != "" {
		parts := strings.Split(v.(string), ".")
		if len(parts) > 0 && parts[0] != "" {
			return parts[0]
		}
	}
	return "15"
}

func resolvePostgresqlSpecCode(ctx context.Context, service PostgresqlService, zone, dbEngine, dbMajorVersion, storageType string, memory, cpu int) (string, error) {
	classes, err := service.DescribePostgresqlClasses(ctx, zone, dbEngine, dbMajorVersion, storageType, "", "")
	if err != nil {
		return "", err
	}
	targetMemoryMB := memory * 1024
	for _, c := range classes {
		if c == nil || c.SpecCode == nil || c.Memory == nil {
			continue
		}
		if c.State != nil && *c.State != 1 {
			continue
		}
		if int(*c.Memory) != targetMemoryMB {
			continue
		}
		if cpu > 0 && c.CPU != nil && int(*c.CPU) != cpu {
			continue
		}
		return *c.SpecCode, nil
	}
	return "", fmt.Errorf("no matching spec_code found for zone=%s db_engine=%s db_major_version=%s storage_type=%s memory=%dGB cpu=%d", zone, dbEngine, dbMajorVersion, storageType, memory, cpu)
}

func resolvePostgresqlCpuCores(ctx context.Context, service PostgresqlService, instanceId string, memory, desiredCpu int) (float64, error) {
	if desiredCpu > 0 {
		return float64(desiredCpu), nil
	}
	inst, has, err := service.DescribePostgresqlInstanceById(ctx, instanceId)
	if err != nil {
		return 0, err
	}
	if has && inst != nil && inst.Zone != nil && inst.DBEngine != nil && inst.DBMajorVersion != nil {
		storageType := POSTGRESQL_STORAGE_TYPE_CLOUD_TCS
		if inst.DBInstanceStorageType != nil && *inst.DBInstanceStorageType != "" {
			storageType = *inst.DBInstanceStorageType
		}
		classes, err := service.DescribePostgresqlClasses(ctx, *inst.Zone, *inst.DBEngine, *inst.DBMajorVersion, storageType, "", "")
		if err == nil {
			targetMemoryMB := memory * 1024
			for _, c := range classes {
				if c != nil && c.Memory != nil && int(*c.Memory) == targetMemoryMB && c.CPU != nil && *c.CPU > 0 {
					return float64(*c.CPU), nil
				}
			}
		}
	}
	if has && inst != nil && inst.DBInstanceCpu != nil && *inst.DBInstanceCpu > 0 {
		return float64(*inst.DBInstanceCpu), nil
	}
	return 0, fmt.Errorf("cpu must be specified or resolvable from DescribeClasses when modifying memory/storage")
}

func resourceTencentCloudPostgresqlInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance.create")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	request := postgresql.NewCreateInstancesRequest()
	zone := d.Get("availability_zone").(string)
	dbEngine := d.Get("db_engine").(string)
	storageType := d.Get("storage_type").(string)
	memory := d.Get("memory").(int)
	cpu := d.Get("cpu").(int)
	dbMajorVersion := resolvePostgresqlMajorVersion(d)

	request.Name = helper.String(d.Get("name").(string))
	request.Zone = &zone
	request.InstanceCount = helper.Uint64(1)
	request.Period = helper.IntUint64(d.Get("period").(int))
	request.AutoRenewFlag = helper.IntInt64(d.Get("auto_renew_flag").(int))
	request.InstanceChargeType = helper.String(d.Get("charge_type").(string))
	request.DBEngine = &dbEngine
	request.DBMajorVersion = &dbMajorVersion
	request.StorageType = &storageType
	request.Storage = helper.IntUint64(d.Get("storage").(int))
	request.AdminName = helper.String(d.Get("root_user").(string))
	request.AdminPassword = helper.String(d.Get("root_password").(string))
	request.Charset = helper.String(d.Get("charset").(string))
	request.ProjectId = helper.IntInt64(d.Get("project_id").(int))

	if v, ok := d.GetOk("engine_version"); ok {
		request.DBVersion = helper.String(v.(string))
	}
	if v, ok := d.GetOk("db_kernel_version"); ok {
		request.DBKernelVersion = helper.String(v.(string))
	}
	if v, ok := d.GetOk("vpc_id"); ok {
		request.VpcId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("subnet_id"); ok {
		request.SubnetId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("platform_project_id"); ok {
		request.PlatformProjectId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("category"); ok {
		request.Category = helper.String(v.(string))
	}
	if v, ok := d.GetOk("sync_mode"); ok {
		request.SyncMode = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("deletion_protection"); ok {
		request.DeletionProtection = helper.Bool(v.(bool))
	}
	if v, ok := d.GetOkExists("need_support_ipv6"); ok {
		request.NeedSupportIpv6 = helper.IntUint64(v.(int))
	}
	if v, ok := d.GetOkExists("need_support_tde"); ok {
		request.NeedSupportTDE = helper.IntUint64(v.(int))
	}
	if v, ok := d.GetOk("kms_key_id"); ok {
		request.KMSKeyId = helper.String(v.(string))
	}
	if v, ok := d.GetOk("kms_region"); ok {
		request.KMSRegion = helper.String(v.(string))
	}
	if v, ok := d.GetOk("security_groups"); ok {
		request.SecurityGroupIds = helper.InterfacesStringsPoint(v.(*schema.Set).List())
	}
	if v, ok := d.GetOk("db_node_set"); ok {
		rawNodes := v.([]interface{})
		nodes := make([]*postgresql.DBNode, 0, len(rawNodes))
		for _, item := range rawNodes {
			nm := item.(map[string]interface{})
			node := &postgresql.DBNode{
				Role: helper.String(nm["role"].(string)),
				Zone: helper.String(nm["zone"].(string)),
			}
			if dcId, ok := nm["dedicated_cluster_id"].(string); ok && dcId != "" {
				node.DedicatedClusterId = helper.String(dcId)
			}
			nodes = append(nodes, node)
		}
		request.DBNodeSet = nodes
	}
	if tags := helper.GetTags(d, "tags"); len(tags) > 0 {
		for k, val := range tags {
			request.TagList = append(request.TagList, &postgresql.Tag{
				TagKey:   helper.String(k),
				TagValue: helper.String(val),
			})
		}
	}

	specCode := d.Get("spec_code").(string)
	if specCode == "" {
		resolved, err := resolvePostgresqlSpecCode(ctx, service, zone, dbEngine, dbMajorVersion, storageType, memory, cpu)
		if err != nil {
			return err
		}
		specCode = resolved
	}
	request.SpecCode = &specCode

	var instanceId string
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		id, e := service.CreatePostgresqlInstance(ctx, request)
		if e != nil {
			return retryError(e)
		}
		instanceId = id
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(instanceId)

	timeoutMinutes := int(d.Timeout(schema.TimeoutCreate).Minutes())
	if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
		return err
	}

	return resourceTencentCloudPostgresqlInstanceRead(d, meta)
}

func resourceTencentCloudPostgresqlInstanceRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	tcClient := meta.(*TencentCloudClient).apiV3Conn
	service := PostgresqlService{client: tcClient}
	instanceId := d.Id()

	var (
		instance *postgresql.DBInstance
		has      bool
	)
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		inst, ok, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
		}
		instance = inst
		has = ok
		return nil
	})
	if err != nil {
		return err
	}

	if !has || instance == nil {
		d.SetId("")
		return nil
	}

	if instance.DBInstanceName != nil {
		_ = d.Set("name", *instance.DBInstanceName)
	}
	if instance.Zone != nil {
		_ = d.Set("availability_zone", *instance.Zone)
	}
	if instance.VpcId != nil {
		_ = d.Set("vpc_id", *instance.VpcId)
	}
	if instance.SubnetId != nil {
		_ = d.Set("subnet_id", *instance.SubnetId)
	}
	if instance.PayType != nil {
		chargeType := COMMON_PAYTYPE_POSTPAID
		if *instance.PayType == POSTGRESQL_PAYTYPE_PREPAID || *instance.PayType == COMMON_PAYTYPE_PREPAID {
			chargeType = COMMON_PAYTYPE_PREPAID
		}
		_ = d.Set("charge_type", chargeType)
	}
	if instance.AutoRenew != nil {
		_ = d.Set("auto_renew_flag", int(*instance.AutoRenew))
	}
	if instance.ProjectId != nil {
		_ = d.Set("project_id", int(*instance.ProjectId))
	}
	if instance.PlatformProjectId != nil {
		_ = d.Set("platform_project_id", *instance.PlatformProjectId)
	}
	if instance.DBEngine != nil {
		_ = d.Set("db_engine", *instance.DBEngine)
	}
	if instance.DBMajorVersion != nil {
		_ = d.Set("db_major_version", *instance.DBMajorVersion)
	}
	if instance.DBVersion != nil {
		_ = d.Set("engine_version", *instance.DBVersion)
	}
	if instance.DBKernelVersion != nil {
		_ = d.Set("db_kernel_version", *instance.DBKernelVersion)
	}
	if instance.DBInstanceClass != nil {
		_ = d.Set("spec_code", *instance.DBInstanceClass)
	}
	if instance.Category != nil {
		_ = d.Set("category", *instance.Category)
	}
	if instance.DBInstanceStorageType != nil && *instance.DBInstanceStorageType != "" {
		_ = d.Set("storage_type", *instance.DBInstanceStorageType)
	}
	if instance.DBInstanceMemory != nil {
		_ = d.Set("memory", int(*instance.DBInstanceMemory))
	}
	if instance.DBInstanceCpu != nil {
		_ = d.Set("cpu", int(*instance.DBInstanceCpu))
	}
	if instance.DBInstanceStorage != nil {
		_ = d.Set("storage", int(*instance.DBInstanceStorage))
	}
	if instance.DBCharset != nil {
		_ = d.Set("charset", *instance.DBCharset)
	}
	if instance.DeletionProtection != nil {
		_ = d.Set("deletion_protection", *instance.DeletionProtection)
	}
	if instance.SupportIpv6 != nil {
		_ = d.Set("need_support_ipv6", int(*instance.SupportIpv6))
	}
	if instance.IsSupportTDE != nil {
		_ = d.Set("need_support_tde", int(*instance.IsSupportTDE))
	}
	if instance.CreateTime != nil {
		_ = d.Set("create_time", *instance.CreateTime)
	}
	if instance.Uid != nil {
		_ = d.Set("uid", int(*instance.Uid))
	}
	if instance.DBInstanceStatus != nil {
		_ = d.Set("db_instance_status", *instance.DBInstanceStatus)
	}

	for _, net := range instance.DBInstanceNetInfo {
		if net == nil || net.NetType == nil {
			continue
		}
		if *net.NetType == "private" || *net.NetType == "inner" {
			if net.Ip != nil {
				_ = d.Set("private_access_ip", *net.Ip)
			}
			if net.Port != nil {
				_ = d.Set("private_access_port", int(*net.Port))
			}
			break
		}
	}

	nodes := make([]map[string]interface{}, 0, len(instance.DBNodeSet))
	for _, node := range instance.DBNodeSet {
		if node == nil {
			continue
		}
		nm := map[string]interface{}{}
		if node.Role != nil {
			nm["role"] = *node.Role
		}
		if node.Zone != nil {
			nm["zone"] = *node.Zone
		}
		if node.DedicatedClusterId != nil && *node.DedicatedClusterId != "" {
			nm["dedicated_cluster_id"] = *node.DedicatedClusterId
		}
		nodes = append(nodes, nm)
	}
	_ = d.Set("db_node_set", nodes)

	// Security groups
	var sgs []*postgresql.SecurityGroup
	if err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlInstanceSecurityGroups(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		sgs = res
		return nil
	}); err == nil {
		sgIDs := make([]string, 0, len(sgs))
		for _, sg := range sgs {
			if sg != nil && sg.SecurityGroupId != nil {
				sgIDs = append(sgIDs, *sg.SecurityGroupId)
			}
		}
		_ = d.Set("security_groups", sgIDs)
	}

	tags := make(map[string]string, len(instance.TagList))
	for _, t := range instance.TagList {
		if t != nil && t.TagKey != nil && t.TagValue != nil {
			tags[*t.TagKey] = *t.TagValue
		}
	}
	if len(tags) == 0 {
		tagService := &TagService{client: tcClient}
		if fetchedTags, err := tagService.DescribeResourceTags(ctx, "postgres", "DBInstanceId", tcClient.Region, instanceId); err == nil && len(fetchedTags) > 0 {
			tags = fetchedTags
		}
	}
	if len(tags) > 0 || len(d.Get("tags").(map[string]interface{})) > 0 {
		_ = d.Set("tags", tags)
	}

	return nil
}

func resourceTencentCloudPostgresqlInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance.update")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	tcClient := meta.(*TencentCloudClient).apiV3Conn
	service := PostgresqlService{client: tcClient}
	instanceId := d.Id()

	d.Partial(true)

	waitSwitch := d.Get("wait_switch").(int)
	switchStartTime := d.Get("switch_start_time").(string)
	switchEndTime := d.Get("switch_end_time").(string)
	timeoutMinutes := int(d.Timeout(schema.TimeoutUpdate).Minutes())

	if d.HasChange("name") {
		name := d.Get("name").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceName(ctx, instanceId, name); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
			return err
		}
	}

	if d.HasChange("memory") || d.HasChange("storage") || d.HasChange("cpu") {
		memory := d.Get("memory").(int)
		storage := d.Get("storage").(int)
		cpu := d.Get("cpu").(int)
		cpuCores, err := resolvePostgresqlCpuCores(ctx, service, instanceId, memory, cpu)
		if err != nil {
			return err
		}

		err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceSpec(ctx, instanceId, memory, storage, cpuCores, waitSwitch, switchStartTime, switchEndTime); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}

		if waitSwitch == POSTGRESQL_KERNEL_UPGRADE_IMMEDIATELY {
			if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
				return err
			}
		}
	}

	if d.HasChange("db_node_set") {
		rawNodes := d.Get("db_node_set").([]interface{})
		nodes := make([]*postgresql.DBNode, 0, len(rawNodes))
		for _, item := range rawNodes {
			nm := item.(map[string]interface{})
			node := &postgresql.DBNode{
				Role: helper.String(nm["role"].(string)),
				Zone: helper.String(nm["zone"].(string)),
			}
			if dcId, ok := nm["dedicated_cluster_id"].(string); ok && dcId != "" {
				node.DedicatedClusterId = helper.String(dcId)
			}
			nodes = append(nodes, node)
		}
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceDeployment(ctx, instanceId, nodes, int64(waitSwitch), switchStartTime, switchEndTime); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if waitSwitch == POSTGRESQL_KERNEL_UPGRADE_IMMEDIATELY {
			if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
				return err
			}
		}
	}

	if d.HasChange("security_groups") {
		sgIDs := helper.InterfacesStringsPoint(d.Get("security_groups").(*schema.Set).List())
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceSecurityGroups(ctx, instanceId, sgIDs); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("project_id") || d.HasChange("platform_project_id") {
		var projectIdPtr *int
		if d.HasChange("project_id") {
			pid := d.Get("project_id").(int)
			projectIdPtr = &pid
		}
		var platformProjectId string
		if d.HasChange("platform_project_id") {
			platformProjectId = d.Get("platform_project_id").(string)
		}
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstancesProject(ctx, instanceId, projectIdPtr, platformProjectId); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("charge_type") {
		chargeType := d.Get("charge_type").(string)
		period := d.Get("period").(int)
		autoRenewFlag := d.Get("auto_renew_flag").(int)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceChargeType(ctx, instanceId, chargeType, period, autoRenewFlag); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
			return err
		}
	} else {
		if d.HasChange("auto_renew_flag") {
			autoRenewFlag := d.Get("auto_renew_flag").(int)
			err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
				if e := service.SetPostgresqlInstanceAutoRenewFlag(ctx, instanceId, autoRenewFlag); e != nil {
					return retryError(e)
				}
				return nil
			})
			if err != nil {
				return err
			}
			if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
				return err
			}
		}
		if d.HasChange("period") && d.Get("charge_type").(string) == COMMON_PAYTYPE_PREPAID {
			period := d.Get("period").(int)
			err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
				if e := service.RenewPostgresqlInstance(ctx, instanceId, period); e != nil {
					return retryError(e)
				}
				return nil
			})
			if err != nil {
				return err
			}
			if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
				return err
			}
		}
	}

	if d.HasChange("deletion_protection") {
		enabled := d.Get("deletion_protection").(bool)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyPostgresqlInstanceDeletionProtection(ctx, instanceId, enabled); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("db_kernel_version") {
		targetKernel := d.Get("db_kernel_version").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.UpgradePostgresqlInstanceKernelVersion(ctx, instanceId, targetKernel, waitSwitch, switchStartTime, switchEndTime); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if waitSwitch == POSTGRESQL_KERNEL_UPGRADE_IMMEDIATELY {
			if err := service.CheckDBInstanceStatus(ctx, instanceId, timeoutMinutes); err != nil {
				return err
			}
		}
	}

	if d.HasChange("root_password") {
		rootUser := d.Get("root_user").(string)
		rootPassword := d.Get("root_password").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ResetPostgresqlAccountPassword(ctx, instanceId, rootUser, rootPassword); e != nil {
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("tags") {
		oldVal, newVal := d.GetChange("tags")
		replaceTags, deleteTags := diffTags(oldVal.(map[string]interface{}), newVal.(map[string]interface{}))
		tagService := &TagService{client: tcClient}
		resourceName := BuildTagResourceName("postgres", "DBInstanceId", tcClient.Region, instanceId)
		if err := tagService.ModifyTags(ctx, resourceName, replaceTags, deleteTags); err != nil {
			return err
		}
	}

	d.Partial(false)
	return resourceTencentCloudPostgresqlInstanceRead(d, meta)
}

func resourceTencentCloudPostgresqlInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_postgresql_instance.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	tcClient := meta.(*TencentCloudClient).apiV3Conn
	service := PostgresqlService{client: tcClient}
	instanceId := d.Id()

	var (
		instance *postgresql.DBInstance
		has      bool
	)
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		inst, ok, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
		}
		instance = inst
		has = ok
		return nil
	})
	if err != nil {
		return err
	}
	if !has || instance == nil {
		return nil
	}

	if d.Get("deletion_protection").(bool) {
		return fmt.Errorf("postgresql instance %s has deletion_protection enabled; disable deletion_protection before destroying", instanceId)
	}

	if instance.DBInstanceStatus == nil || *instance.DBInstanceStatus != POSTGRESQL_STATUS_ISOLATED {
		err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.IsolatePostgresqlInstance(ctx, instanceId); e != nil {
				return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
			}
			return nil
		})
		if err != nil {
			return err
		}

		err = resource.Retry(5*readRetryTimeout, func() *resource.RetryError {
			inst, ok, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
			if e != nil {
				return retryError(e)
			}
			if !ok || inst == nil || (inst.DBInstanceStatus != nil && *inst.DBInstanceStatus == POSTGRESQL_STATUS_ISOLATED) {
				return nil
			}
			return resource.RetryableError(fmt.Errorf("waiting for postgresql instance %s to be isolated, current status=%s", instanceId, helper.PString(inst.DBInstanceStatus)))
		})
		if err != nil {
			return err
		}
	}

	err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.DeletePostgresqlInstance(ctx, instanceId); e != nil {
			if isPostgresqlNotFoundErr(e) {
				return nil
			}
			return retryError(e, postgresql.OPERATIONDENIED_INSTANCESTATUSLIMITOPERROR)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return resource.Retry(readRetryTimeout, func() *resource.RetryError {
		_, ok, e := service.DescribePostgresqlInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(e)
		}
		if ok {
			return resource.RetryableError(fmt.Errorf("postgresql instance %s still exists after destroy", instanceId))
		}
		return nil
	})
}
