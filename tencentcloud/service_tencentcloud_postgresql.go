package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	sdkErrors "terraform-provider-tencentcloudenterprise/sdk/common/errors"
	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"terraform-provider-tencentcloudenterprise/tencentcloud/ratelimit"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/pkg/errors"
)

// PostgresqlService provides TencentDB for PostgreSQL API operations.
type PostgresqlService struct {
	client *connectivity.TencentCloudClient
}

func isPostgresqlNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	if sdkErr, ok := errors.Cause(err).(*sdkErrors.CloudSDKError); ok {
		switch sdkErr.GetCode() {
		case postgresql.INSTANCENOTEXIST,
			postgresql.RESOURCENOTFOUND_INSTANCENOTFOUNDERROR,
			postgresql.INVALIDPARAMETERVALUE_INSTANCENOTEXIST,
			postgresql.OPERATIONDENIED_RESOURCENOTFOUNDERROR,
			postgresql.OPERATIONDENIED_RESOURCENOTFUNDERROR,
			postgresql.ACCOUNTNOTEXIST,
			postgresql.INVALIDPARAMETERVALUE_ACCOUNTNOTEXIST,
			postgresql.INVALIDPARAMETERVALUE_ACCOUNTNOTEXISTERROR:
			return true
		}
	}
	return false
}

// DescribePostgresqlRegions queries available sellable regions for PostgreSQL.
func (me *PostgresqlService) DescribePostgresqlRegions(ctx context.Context) (regionSet []*postgresql.RegionInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeRegionsRequest()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeRegions(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		regionSet = response.Response.RegionSet
	}
	return
}

// DescribePostgresqlZones queries available sellable zones for PostgreSQL.
func (me *PostgresqlService) DescribePostgresqlZones(ctx context.Context, storageType string) (zoneSet []*postgresql.ZoneInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeZonesRequest()
	if storageType != "" {
		request.StorageType = &storageType
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeZones(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		zoneSet = response.Response.ZoneSet
	}
	return
}

// DescribePostgresqlDBVersions queries supported PostgreSQL versions.
func (me *PostgresqlService) DescribePostgresqlDBVersions(ctx context.Context, storageType string) (versionSet []*postgresql.Version, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBVersionsRequest()
	if storageType != "" {
		request.StorageType = &storageType
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDBVersions(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		versionSet = response.Response.VersionSet
	}
	return
}

// DescribePostgresqlClasses queries sellable instance specifications for PostgreSQL.
func (me *PostgresqlService) DescribePostgresqlClasses(ctx context.Context, zone, dbEngine, dbMajorVersion, storageType, classType, instanceCategory string) (classInfoSet []*postgresql.ClassInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeClassesRequest()
	request.Zone = &zone
	request.DBEngine = &dbEngine
	request.DBMajorVersion = &dbMajorVersion
	if storageType != "" {
		request.StorageType = &storageType
	}
	if classType != "" {
		request.ClassType = &classType
	}
	if instanceCategory != "" {
		request.InstanceCategory = &instanceCategory
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeClasses(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		classInfoSet = response.Response.ClassInfoSet
	}
	return
}

// DescribePostgresqlDefaultParameters queries default parameters for a PostgreSQL engine and major version.
func (me *PostgresqlService) DescribePostgresqlDefaultParameters(ctx context.Context, dbEngine, dbMajorVersion string) (paramInfoSet []*postgresql.ParamInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDefaultParametersRequest()
	request.DBEngine = &dbEngine
	request.DBMajorVersion = &dbMajorVersion

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDefaultParameters(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		paramInfoSet = response.Response.ParamInfoSet
	}
	return
}

// DescribePostgresqlOrders queries PostgreSQL order details by deal names.
func (me *PostgresqlService) DescribePostgresqlOrders(ctx context.Context, dealNames []*string) (deals []*postgresql.PgDeal, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeOrdersRequest()
	request.DealNames = dealNames

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeOrders(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		deals = response.Response.Deals
	}
	return
}

// CreatePostgresqlInstance creates a PostgreSQL instance and returns its instance ID.
func (me *PostgresqlService) CreatePostgresqlInstance(ctx context.Context, request *postgresql.CreateInstancesRequest) (instanceId string, errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().CreateInstances(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil {
		errRet = errors.New("TencentCloud SDK returns nil response for CreateInstances")
		return
	}

	if len(response.Response.DBInstanceIdSet) > 0 && response.Response.DBInstanceIdSet[0] != nil {
		instanceId = *response.Response.DBInstanceIdSet[0]
		return
	}

	if len(response.Response.DealNames) == 0 {
		errRet = errors.New("TencentCloud SDK returns empty DBInstanceIdSet and DealNames")
		return
	}

	var deals []*postgresql.PgDeal
	err = resource.Retry(readRetryTimeout, func() *resource.RetryError {
		var inErr error
		deals, inErr = me.DescribePostgresqlOrders(ctx, response.Response.DealNames)
		if inErr != nil {
			return retryError(inErr)
		}
		if len(deals) == 0 || len(deals[0].DBInstanceIdSet) == 0 {
			return resource.RetryableError(fmt.Errorf("waiting for deal %s to produce DBInstanceIdSet", *response.Response.DealNames[0]))
		}
		return nil
	})
	if err != nil {
		errRet = err
		return
	}

	if len(deals) > 0 && len(deals[0].DBInstanceIdSet) > 0 && deals[0].DBInstanceIdSet[0] != nil {
		instanceId = *deals[0].DBInstanceIdSet[0]
		return
	}

	errRet = errors.New("cannot resolve DBInstanceId from CreateInstances or DescribeOrders")
	return
}

// DescribePostgresqlInstanceById queries a single PostgreSQL instance attribute by ID.
func (me *PostgresqlService) DescribePostgresqlInstanceById(ctx context.Context, instanceId string) (instance *postgresql.DBInstance, has bool, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBInstanceAttributeRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDBInstanceAttribute(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil, false, nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || response.Response.DBInstance == nil {
		return nil, false, nil
	}
	instance = response.Response.DBInstance
	if instance.DBInstanceStatus != nil && *instance.DBInstanceStatus == POSTGRESQL_STATUS_OFFLINE {
		return nil, false, nil
	}
	has = true
	return
}

// DescribePostgresqlInstances queries PostgreSQL instances with optional filters and pagination.
func (me *PostgresqlService) DescribePostgresqlInstances(ctx context.Context, filters []*postgresql.Filter) (instances []*postgresql.DBInstance, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBInstancesRequest()
	if len(filters) > 0 {
		request.Filters = filters
	}
	var offset uint64 = 0
	var limit uint64 = 100

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for {
		request.Offset = &offset
		request.Limit = &limit
		ratelimit.Check(request.GetAction())
		response, err := me.client.UsePostgresqlClient().DescribeDBInstances(request)
		if err != nil {
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil {
			break
		}
		instances = append(instances, response.Response.DBInstanceSet...)
		if uint64(len(response.Response.DBInstanceSet)) < limit {
			break
		}
		offset += limit
	}
	return
}

// CheckDBInstanceStatus polls until the PostgreSQL instance reaches running status.
func (me *PostgresqlService) CheckDBInstanceStatus(ctx context.Context, instanceId string, retryMinutes ...int) error {
	timeout := 3 * readRetryTimeout
	if len(retryMinutes) > 0 && retryMinutes[0] > 0 {
		timeout = time.Duration(retryMinutes[0]) * time.Minute
	}

	conf := BuildStateChangeConf(
		POSTGRESQL_RETRYABLE_STATUS,
		[]string{POSTGRESQL_STAUTS_RUNNING},
		timeout,
		3*time.Second,
		me.PostgresqlInstanceStateRefreshFunc(ctx, instanceId, []string{POSTGRESQL_STATUS_OFFLINE}),
	)
	if _, err := conf.WaitForStateContext(ctx); err != nil {
		return err
	}
	return nil
}

// PostgresqlInstanceStateRefreshFunc returns a StateRefreshFunc for PostgreSQL instance status.
func (me *PostgresqlService) PostgresqlInstanceStateRefreshFunc(ctx context.Context, instanceId string, failStates []string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		instance, has, err := me.DescribePostgresqlInstanceById(ctx, instanceId)
		if err != nil {
			return nil, "", err
		}
		if !has || instance == nil || instance.DBInstanceStatus == nil {
			return nil, POSTGRESQL_STATUS_OFFLINE, nil
		}
		status := *instance.DBInstanceStatus
		for _, fail := range failStates {
			if status == fail {
				return instance, status, fmt.Errorf("postgresql instance %s entered failed state %s", instanceId, status)
			}
		}
		return instance, status, nil
	}
}

// ModifyPostgresqlInstanceName modifies a PostgreSQL instance name.
func (me *PostgresqlService) ModifyPostgresqlInstanceName(ctx context.Context, instanceId, name string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceNameRequest()
	request.DBInstanceId = &instanceId
	request.InstanceName = &name

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceName(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlInstanceSpec modifies memory, storage, and CPU cores of a PostgreSQL instance.
// Note: TCE requires CpuCores (float64) on ModifyDBInstanceSpec.
func (me *PostgresqlService) ModifyPostgresqlInstanceSpec(ctx context.Context, instanceId string, memory, storage int, cpuCores float64, switchTag int, switchStartTime, switchEndTime string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceSpecRequest()
	request.DBInstanceId = &instanceId
	request.Memory = helper.IntUint64(memory)
	request.Storage = helper.IntUint64(storage)
	request.CpuCores = helper.Float64(cpuCores)
	if cpuCores > 0 {
		request.Cpu = helper.IntUint64(int(cpuCores))
	}
	request.SwitchTag = helper.IntUint64(switchTag)
	if switchStartTime != "" {
		request.SwitchStartTime = &switchStartTime
	}
	if switchEndTime != "" {
		request.SwitchEndTime = &switchEndTime
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceSpec(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlInstanceDeployment modifies the node zone deployment of a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlInstanceDeployment(ctx context.Context, instanceId string, dbNodeSet []*postgresql.DBNode, switchTag int64, switchStartTime, switchEndTime string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceDeploymentRequest()
	request.DBInstanceId = &instanceId
	request.DBNodeSet = dbNodeSet
	request.SwitchTag = &switchTag
	if switchStartTime != "" {
		request.SwitchStartTime = &switchStartTime
	}
	if switchEndTime != "" {
		request.SwitchEndTime = &switchEndTime
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceDeployment(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlInstanceSecurityGroups binds security groups to a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlInstanceSecurityGroups(ctx context.Context, instanceId string, securityGroupIds []*string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceSecurityGroupsRequest()
	request.DBInstanceId = &instanceId
	request.SecurityGroupIdSet = securityGroupIds

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceSecurityGroups(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DescribePostgresqlInstanceSecurityGroups queries security groups associated with a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlInstanceSecurityGroups(ctx context.Context, instanceId string) (groups []*postgresql.SecurityGroup, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBInstanceSecurityGroupsRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDBInstanceSecurityGroups(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil, nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		groups = response.Response.SecurityGroupSet
	}
	return
}

// ModifyPostgresqlInstancesProject moves a PostgreSQL instance to a project or TCE platform project.
func (me *PostgresqlService) ModifyPostgresqlInstancesProject(ctx context.Context, instanceId string, projectId *int, platformProjectId string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstancesProjectRequest()
	request.DBInstanceIdSet = []*string{&instanceId}
	if projectId != nil {
		request.ProjectId = helper.String(strconv.Itoa(*projectId))
	}
	if platformProjectId != "" {
		request.PlatformProjectId = &platformProjectId
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstancesProject(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlInstanceChargeType modifies the billing mode of a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlInstanceChargeType(ctx context.Context, instanceId, chargeType string, period, autoRenewFlag int) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceChargeTypeRequest()
	request.DBInstanceId = &instanceId
	request.InstanceChargeType = &chargeType
	request.Period = helper.IntInt64(period)
	request.AutoRenewFlag = helper.IntInt64(autoRenewFlag)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceChargeType(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// SetPostgresqlInstanceAutoRenewFlag updates the auto-renew flag of a prepaid PostgreSQL instance.
func (me *PostgresqlService) SetPostgresqlInstanceAutoRenewFlag(ctx context.Context, instanceId string, autoRenewFlag int) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewSetAutoRenewFlagRequest()
	request.DBInstanceIdSet = []*string{&instanceId}
	request.AutoRenewFlag = helper.IntInt64(autoRenewFlag)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().SetAutoRenewFlag(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// RenewPostgresqlInstance renews a prepaid PostgreSQL instance for the specified period.
func (me *PostgresqlService) RenewPostgresqlInstance(ctx context.Context, instanceId string, period int) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewRenewInstanceRequest()
	request.DBInstanceId = &instanceId
	request.Period = helper.IntInt64(period)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().RenewInstance(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlInstanceDeletionProtection updates deletion protection for a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlInstanceDeletionProtection(ctx context.Context, instanceId string, enabled bool) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceDeletionProtectionRequest()
	request.DBInstanceId = &instanceId
	request.DeletionProtection = &enabled

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceDeletionProtection(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// UpgradePostgresqlInstanceKernelVersion upgrades the kernel version of a PostgreSQL instance.
func (me *PostgresqlService) UpgradePostgresqlInstanceKernelVersion(ctx context.Context, instanceId, targetKernelVersion string, switchTag int, switchStartTime, switchEndTime string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewUpgradeDBInstanceKernelVersionRequest()
	request.DBInstanceId = &instanceId
	request.TargetDBKernelVersion = &targetKernelVersion
	request.SwitchTag = helper.IntUint64(switchTag)
	if switchStartTime != "" {
		request.SwitchStartTime = &switchStartTime
	}
	if switchEndTime != "" {
		request.SwitchEndTime = &switchEndTime
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().UpgradeDBInstanceKernelVersion(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// IsolatePostgresqlInstance isolates a PostgreSQL instance.
func (me *PostgresqlService) IsolatePostgresqlInstance(ctx context.Context, instanceId string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewIsolateDBInstancesRequest()
	request.DBInstanceIdSet = []*string{&instanceId}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().IsolateDBInstances(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DisIsolatePostgresqlInstance restores an isolated PostgreSQL instance.
func (me *PostgresqlService) DisIsolatePostgresqlInstance(ctx context.Context, instanceId string, period int64) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDisIsolateDBInstancesRequest()
	request.DBInstanceIdSet = []*string{&instanceId}
	if period > 0 {
		request.Period = &period
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DisIsolateDBInstances(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DeletePostgresqlInstance permanently destroys an isolated PostgreSQL instance.
func (me *PostgresqlService) DeletePostgresqlInstance(ctx context.Context, instanceId string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDestroyDBInstanceRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DestroyDBInstance(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DescribePostgresqlEncryptionKeys queries encryption keys configured for a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlEncryptionKeys(ctx context.Context, instanceId string) (keys []*postgresql.EncryptionKey, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeEncryptionKeysRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeEncryptionKeys(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		keys = response.Response.EncryptionKeys
	}
	return
}

// DescribePostgresqlTasks queries async tasks for a PostgreSQL instance or task ID.
func (me *PostgresqlService) DescribePostgresqlTasks(ctx context.Context, instanceId string, taskId *uint64) (tasks []*postgresql.TaskSet, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeTasksRequest()
	if instanceId != "" {
		request.DBInstanceId = &instanceId
	}
	if taskId != nil {
		request.TaskId = taskId
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeTasks(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		tasks = response.Response.TaskSet
	}
	return
}

// CreatePostgresqlAccount creates a database account on a PostgreSQL instance.
func (me *PostgresqlService) CreatePostgresqlAccount(ctx context.Context, request *postgresql.CreateAccountRequest) (errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().CreateAccount(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DescribePostgresqlAccounts queries all accounts of a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlAccounts(ctx context.Context, instanceId string) (accounts []*postgresql.AccountInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeAccountsRequest()
	request.DBInstanceId = &instanceId
	var offset int64 = 0
	var limit int64 = 100

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for {
		request.Offset = &offset
		request.Limit = &limit
		ratelimit.Check(request.GetAction())
		response, err := me.client.UsePostgresqlClient().DescribeAccounts(request)
		if err != nil {
			if isPostgresqlNotFoundErr(err) {
				return nil, nil
			}
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil {
			break
		}
		accounts = append(accounts, response.Response.Details...)
		if int64(len(response.Response.Details)) < limit {
			break
		}
		offset += limit
	}
	return
}

// DescribePostgresqlAccountById queries a specific account by instanceId and userName.
func (me *PostgresqlService) DescribePostgresqlAccountById(ctx context.Context, instanceId, userName string) (account *postgresql.AccountInfo, errRet error) {
	accounts, err := me.DescribePostgresqlAccounts(ctx, instanceId)
	if err != nil {
		return nil, err
	}
	for _, acc := range accounts {
		if acc != nil && acc.UserName != nil && strings.EqualFold(*acc.UserName, userName) {
			return acc, nil
		}
	}
	return nil, nil
}

// ResetPostgresqlAccountPassword resets the password of a PostgreSQL account.
func (me *PostgresqlService) ResetPostgresqlAccountPassword(ctx context.Context, instanceId, userName, password string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewResetAccountPasswordRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName
	request.Password = &password

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ResetAccountPassword(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// ModifyPostgresqlAccountRemark updates the remark of a PostgreSQL account.
func (me *PostgresqlService) ModifyPostgresqlAccountRemark(ctx context.Context, instanceId, userName, remark string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyAccountRemarkRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName
	request.Remark = &remark

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyAccountRemark(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// LockPostgresqlAccount locks a PostgreSQL account.
func (me *PostgresqlService) LockPostgresqlAccount(ctx context.Context, instanceId, userName string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewLockAccountRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().LockAccount(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// UnlockPostgresqlAccount unlocks a PostgreSQL account.
func (me *PostgresqlService) UnlockPostgresqlAccount(ctx context.Context, instanceId, userName string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewUnlockAccountRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().UnlockAccount(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DeletePostgresqlAccount deletes a PostgreSQL account.
func (me *PostgresqlService) DeletePostgresqlAccount(ctx context.Context, instanceId, userName string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDeleteAccountRequest()
	request.DBInstanceId = &instanceId
	request.UserName = &userName

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DeleteAccount(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// CreatePostgresqlDatabase creates a database on a PostgreSQL instance.
func (me *PostgresqlService) CreatePostgresqlDatabase(ctx context.Context, request *postgresql.CreateDatabaseRequest) (errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().CreateDatabase(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DescribePostgresqlDatabases queries databases on a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlDatabases(ctx context.Context, instanceId string, filters []*postgresql.Filter) (databases []*postgresql.Database, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDatabasesRequest()
	request.DBInstanceId = &instanceId
	if len(filters) > 0 {
		request.Filters = filters
	}
	var offset uint64 = 0
	var limit uint64 = 100

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	for {
		request.Offset = &offset
		request.Limit = &limit
		ratelimit.Check(request.GetAction())
		response, err := me.client.UsePostgresqlClient().DescribeDatabases(request)
		if err != nil {
			if isPostgresqlNotFoundErr(err) {
				return nil, nil
			}
			errRet = err
			return
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

		if response == nil || response.Response == nil {
			break
		}
		databases = append(databases, response.Response.Databases...)
		if uint64(len(response.Response.Databases)) < limit {
			break
		}
		offset += limit
	}
	return
}

// DescribePostgresqlDatabaseById queries a single database on a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlDatabaseById(ctx context.Context, instanceId, databaseName string) (database *postgresql.Database, errRet error) {
	databases, err := me.DescribePostgresqlDatabases(ctx, instanceId, nil)
	if err != nil {
		return nil, err
	}
	for _, db := range databases {
		if db != nil && db.DatabaseName != nil && *db.DatabaseName == databaseName {
			return db, nil
		}
	}
	return nil, nil
}

// ModifyPostgresqlDatabaseOwner changes the owner of a PostgreSQL database.
func (me *PostgresqlService) ModifyPostgresqlDatabaseOwner(ctx context.Context, instanceId, databaseName, owner string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDatabaseOwnerRequest()
	request.DBInstanceId = &instanceId
	request.DatabaseName = &databaseName
	request.DatabaseOwner = &owner

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDatabaseOwner(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DeletePostgresqlDatabase deletes a database from a PostgreSQL instance.
func (me *PostgresqlService) DeletePostgresqlDatabase(ctx context.Context, instanceId, databaseName string) (errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDeleteDatabaseRequest()
	request.DBInstanceId = &instanceId
	request.DatabaseName = &databaseName

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DeleteDatabase(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// CreatePostgresqlDBInstanceNetworkAccess creates a VPC network access endpoint for a PostgreSQL instance.
func (me *PostgresqlService) CreatePostgresqlDBInstanceNetworkAccess(ctx context.Context, request *postgresql.CreateDBInstanceNetworkAccessRequest) (flowId, taskId *int64, errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().CreateDBInstanceNetworkAccess(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		flowId = response.Response.FlowId
		taskId = response.Response.TaskId
	}
	return
}

// DeletePostgresqlDBInstanceNetworkAccess deletes a VPC network access endpoint of a PostgreSQL instance.
func (me *PostgresqlService) DeletePostgresqlDBInstanceNetworkAccess(ctx context.Context, instanceId, vpcId, subnetId, vip string) (flowId, taskId *int64, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDeleteDBInstanceNetworkAccessRequest()
	request.DBInstanceId = &instanceId
	request.VpcId = &vpcId
	request.SubnetId = &subnetId
	request.Vip = &vip

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DeleteDBInstanceNetworkAccess(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		flowId = response.Response.FlowId
		taskId = response.Response.TaskId
	}
	return
}

// DescribePostgresqlDBInstanceNetworkAccessById queries network access info for an instance.
func (me *PostgresqlService) DescribePostgresqlDBInstanceNetworkAccessById(ctx context.Context, instanceId string) (*postgresql.DBInstance, error) {
	instance, has, err := me.DescribePostgresqlInstanceById(ctx, instanceId)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return instance, nil
}

// DescribePostgresqlDBInstanceParameters queries parameters of a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlDBInstanceParameters(ctx context.Context, instanceId, paramName string) (detail []*postgresql.ParamInfo, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBInstanceParametersRequest()
	request.DBInstanceId = &instanceId
	if paramName != "" {
		request.ParamName = &paramName
	}

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDBInstanceParameters(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil, nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		detail = response.Response.Detail
	}
	return
}

// ModifyPostgresqlDBInstanceParameters modifies parameters of a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlDBInstanceParameters(ctx context.Context, instanceId string, paramList []*postgresql.ParamEntry) (taskId *int64, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewModifyDBInstanceParametersRequest()
	request.DBInstanceId = &instanceId
	request.ParamList = paramList

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceParameters(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		taskId = response.Response.TaskId
	}
	return
}

// DescribePostgresqlBackupPlans queries backup plans for a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlBackupPlans(ctx context.Context, instanceId string) (plans []*postgresql.BackupPlan, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeBackupPlansRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeBackupPlans(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil, nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response != nil && response.Response != nil {
		plans = response.Response.Plans
	}
	return
}

// ModifyPostgresqlBackupPlan updates a PostgreSQL backup plan.
func (me *PostgresqlService) ModifyPostgresqlBackupPlan(ctx context.Context, request *postgresql.ModifyBackupPlanRequest) (errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyBackupPlan(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}

// DescribePostgresqlDBInstanceHAConfig queries HA replication config for a PostgreSQL instance.
func (me *PostgresqlService) DescribePostgresqlDBInstanceHAConfig(ctx context.Context, instanceId string) (resp *postgresql.DescribeDBInstanceHAConfigResponse, errRet error) {
	logId := getLogId(ctx)
	request := postgresql.NewDescribeDBInstanceHAConfigRequest()
	request.DBInstanceId = &instanceId

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().DescribeDBInstanceHAConfig(request)
	if err != nil {
		if isPostgresqlNotFoundErr(err) {
			return nil, nil
		}
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	resp = response
	return
}

// ModifyPostgresqlDBInstanceHAConfig updates HA replication config for a PostgreSQL instance.
func (me *PostgresqlService) ModifyPostgresqlDBInstanceHAConfig(ctx context.Context, request *postgresql.ModifyDBInstanceHAConfigRequest) (errRet error) {
	logId := getLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITICAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	ratelimit.Check(request.GetAction())
	response, err := me.client.UsePostgresqlClient().ModifyDBInstanceHAConfig(request)
	if err != nil {
		errRet = err
		return
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return
}
