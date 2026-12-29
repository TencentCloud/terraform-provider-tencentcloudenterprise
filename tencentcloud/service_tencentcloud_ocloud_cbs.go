package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strings"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"terraform-provider-tencentcloudenterprise/tencentcloud/ratelimit"
)

type OcloudCbsService struct {
	client *connectivity.TencentCloudClient
}

func isOcloudDiskDeleted(disk *ocloudcbs.Disk) bool {
	if disk == nil {
		return true
	}
	if disk.LifeState != nil && strings.EqualFold(strings.TrimSpace(*disk.LifeState), "deleted") {
		return true
	}
	if disk.DiskState != nil {
		switch strings.ToUpper(strings.TrimSpace(*disk.DiskState)) {
		case "POSTPAY_TO_RECYCLE", "TO_RECYCLE", "TORECYCLE", "RECYCLING", "RECYCLED":
			return true
		}
	}
	return false
}

func isOcloudSnapshotDeleted(snap *ocloudcbs.Snapshot) bool {
	if snap == nil {
		return true
	}
	if snap.SnapshotState != nil {
		switch strings.ToUpper(strings.TrimSpace(*snap.SnapshotState)) {
		case "DELETED", "DELETING":
			return true
		}
	}
	return false
}

func (me *OcloudCbsService) DescribeDiskById(ctx context.Context, diskId string) (*ocloudcbs.Disk, error) {
	logId := getLogId(ctx)
	request := ocloudcbs.NewDescribeDisksRequest()
	request.Filters = []*ocloudcbs.Filter{
		{
			Name:   helper.String("disk-id"),
			Values: []*string{helper.String(diskId)},
		},
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().DescribeDisks(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || len(response.Response.DiskSet) == 0 {
		return nil, nil
	}
	for _, disk := range response.Response.DiskSet {
		if disk == nil || disk.DiskId == nil || *disk.DiskId != diskId {
			continue
		}
		if isOcloudDiskDeleted(disk) {
			return nil, nil
		}
		return disk, nil
	}
	return nil, nil
}

func (me *OcloudCbsService) DescribeDisksByFilter(ctx context.Context, diskId, diskName, zone string) ([]*ocloudcbs.Disk, error) {
	logId := getLogId(ctx)
	var result []*ocloudcbs.Disk

	if diskId != "" {
		disk, err := me.DescribeDiskById(ctx, diskId)
		if err != nil {
			return nil, err
		}
		if disk == nil {
			return result, nil
		}
		if diskName != "" && (disk.DiskName == nil || *disk.DiskName != diskName) {
			return result, nil
		}
		if zone != "" && (disk.Placement == nil || disk.Placement.Zone == nil || *disk.Placement.Zone != zone) {
			return result, nil
		}
		return append(result, disk), nil
	}

	var offset uint64 = 0
	var limit uint64 = 100
	for {
		request := ocloudcbs.NewDescribeDisksRequest()
		request.Offset = &offset
		request.Limit = &limit

		var filters []*ocloudcbs.Filter
		if diskName != "" {
			filters = append(filters, &ocloudcbs.Filter{
				Name:   helper.String("disk-name"),
				Values: []*string{helper.String(diskName)},
			})
		}
		if zone != "" {
			filters = append(filters, &ocloudcbs.Filter{
				Name:   helper.String("zone"),
				Values: []*string{helper.String(zone)},
			})
		}
		if len(filters) > 0 {
			request.Filters = filters
		}

		ratelimit.Check(request.GetAction())
		response, err := me.client.UseOcloudCbsClient().DescribeDisks(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return nil, err
		}
		if response == nil || response.Response == nil || len(response.Response.DiskSet) == 0 {
			break
		}
		for _, disk := range response.Response.DiskSet {
			if isOcloudDiskDeleted(disk) {
				continue
			}
			if diskName != "" && (disk.DiskName == nil || *disk.DiskName != diskName) {
				continue
			}
			if zone != "" && (disk.Placement == nil || disk.Placement.Zone == nil || *disk.Placement.Zone != zone) {
				continue
			}
			result = append(result, disk)
		}
		if uint64(len(response.Response.DiskSet)) < limit {
			break
		}
		offset += limit
	}

	return result, nil
}

func (me *OcloudCbsService) CreateDisk(ctx context.Context, zone, diskType, diskName, chargeType string, diskSize, projectId uint64, internalDirectCreate bool, storagePoolGroup, encrypt string) (string, error) {
	logId := getLogId(ctx)
	request := ocloudcbs.NewCreateDisksRequest()
	request.DiskType = helper.String(diskType)
	request.DiskName = helper.String(diskName)
	request.DiskCount = helper.Uint64(1)
	request.DiskChargeType = helper.String(chargeType)
	request.DiskSize = helper.Uint64(diskSize)
	request.InternalDirectCreate = helper.Bool(internalDirectCreate)
	request.Placement = &ocloudcbs.Placement{
		Zone:      helper.String(zone),
		ProjectId: helper.Uint64(projectId),
	}
	if storagePoolGroup != "" {
		request.DiskStoragePoolGroup = helper.String(storagePoolGroup)
	}
	if encrypt != "" {
		request.Encrypt = helper.String(encrypt)
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().CreateDisks(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return "", err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || len(response.Response.DiskIdSet) == 0 || response.Response.DiskIdSet[0] == nil {
		return "", fmt.Errorf("CreateDisks returned empty DiskIdSet")
	}
	return *response.Response.DiskIdSet[0], nil
}

func (me *OcloudCbsService) ModifyDiskName(ctx context.Context, diskId, diskName string) error {
	logId := getLogId(ctx)
	request := ocloudcbs.NewModifyDiskAttributesRequest()
	request.DiskIds = []*string{helper.String(diskId)}
	request.DiskName = helper.String(diskName)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().ModifyDiskAttributes(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) ResizeDisk(ctx context.Context, diskId string, diskSize uint64) error {
	logId := getLogId(ctx)
	request := ocloudcbs.NewResizeDiskRequest()
	request.DiskId = helper.String(diskId)
	request.DiskSize = helper.Uint64(diskSize)
	request.InternalDirectResize = helper.Bool(true)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().ResizeDisk(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) TerminateDisk(ctx context.Context, diskId string) error {
	logId := getLogId(ctx)
	request := ocloudcbs.NewTerminateDisksRequest()
	request.DiskIds = []*string{helper.String(diskId)}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().TerminateDisks(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) AttachDisk(ctx context.Context, diskId, instanceId, instanceType string, deleteWithInstance bool) error {
	logId := getLogId(ctx)
	if instanceType == "" {
		instanceType = "RAW_CVM"
	}
	request := ocloudcbs.NewAttachDisksRequest()
	request.DiskIds = []*string{helper.String(diskId)}
	request.InstanceId = helper.String(instanceId)
	request.InstanceType = helper.String(instanceType)
	if deleteWithInstance {
		request.DeleteWithInstance = helper.Bool(true)
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().AttachDisks(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) DetachDisk(ctx context.Context, diskId string, forceDetach bool) error {
	logId := getLogId(ctx)
	request := ocloudcbs.NewDetachDisksRequest()
	request.DiskIds = []*string{helper.String(diskId)}
	if forceDetach {
		request.ForceDetach = helper.Bool(true)
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().DetachDisks(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) CreateSnapshot(ctx context.Context, diskId, snapshotName string, projectId *int64, internalDirectCreate bool) (string, error) {
	logId := getLogId(ctx)
	request := ocloudcbs.NewCreateSnapshotRequest()
	request.DiskId = helper.String(diskId)
	request.SnapshotName = helper.String(snapshotName)
	request.InternalDirectCreate = helper.Bool(internalDirectCreate)
	if projectId != nil {
		request.ProjectId = projectId
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().CreateSnapshot(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return "", err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || response.Response.SnapshotId == nil || *response.Response.SnapshotId == "" {
		return "", fmt.Errorf("CreateSnapshot returned empty SnapshotId")
	}
	return *response.Response.SnapshotId, nil
}

func (me *OcloudCbsService) DescribeSnapshotById(ctx context.Context, snapshotId string) (*ocloudcbs.Snapshot, error) {
	logId := getLogId(ctx)
	request := ocloudcbs.NewDescribeSnapshotsRequest()
	request.SnapshotIds = []*string{helper.String(snapshotId)}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().DescribeSnapshots(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || len(response.Response.SnapshotSet) == 0 {
		return nil, nil
	}
	for _, snap := range response.Response.SnapshotSet {
		if snap == nil || snap.SnapshotId == nil || *snap.SnapshotId != snapshotId {
			continue
		}
		if isOcloudSnapshotDeleted(snap) {
			return nil, nil
		}
		return snap, nil
	}
	return nil, nil
}

func (me *OcloudCbsService) DescribeSnapshotsByFilter(ctx context.Context, snapshotId, snapshotName, diskId string) ([]*ocloudcbs.Snapshot, error) {
	logId := getLogId(ctx)
	var result []*ocloudcbs.Snapshot

	if snapshotId != "" {
		snap, err := me.DescribeSnapshotById(ctx, snapshotId)
		if err != nil {
			return nil, err
		}
		if snap == nil {
			return result, nil
		}
		if snapshotName != "" && (snap.SnapshotName == nil || *snap.SnapshotName != snapshotName) {
			return result, nil
		}
		if diskId != "" && (snap.DiskId == nil || *snap.DiskId != diskId) {
			return result, nil
		}
		return append(result, snap), nil
	}

	var offset uint64 = 0
	var limit uint64 = 100
	for {
		request := ocloudcbs.NewDescribeSnapshotsRequest()
		request.Offset = &offset
		request.Limit = &limit

		var filters []*ocloudcbs.Filter
		if snapshotName != "" {
			filters = append(filters, &ocloudcbs.Filter{
				Name:   helper.String("snapshot-name"),
				Values: []*string{helper.String(snapshotName)},
			})
		}
		if diskId != "" {
			filters = append(filters, &ocloudcbs.Filter{
				Name:   helper.String("disk-id"),
				Values: []*string{helper.String(diskId)},
			})
		}
		if len(filters) > 0 {
			request.Filters = filters
		}

		ratelimit.Check(request.GetAction())
		response, err := me.client.UseOcloudCbsClient().DescribeSnapshots(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return nil, err
		}
		if response == nil || response.Response == nil || len(response.Response.SnapshotSet) == 0 {
			break
		}
		for _, snap := range response.Response.SnapshotSet {
			if isOcloudSnapshotDeleted(snap) {
				continue
			}
			if snapshotName != "" && (snap.SnapshotName == nil || *snap.SnapshotName != snapshotName) {
				continue
			}
			if diskId != "" && (snap.DiskId == nil || *snap.DiskId != diskId) {
				continue
			}
			result = append(result, snap)
		}
		if uint64(len(response.Response.SnapshotSet)) < limit {
			break
		}
		offset += limit
	}

	return result, nil
}

func (me *OcloudCbsService) DeleteSnapshot(ctx context.Context, snapshotId string) error {
	logId := getLogId(ctx)
	request := ocloudcbs.NewDeleteSnapshotsRequest()
	request.SnapshotIds = []*string{helper.String(snapshotId)}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().DeleteSnapshots(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return nil
}

func (me *OcloudCbsService) DescribeDiskStoragePoolGroups(ctx context.Context, limit uint64) (*ocloudcbs.DescribeDiskStoragePoolGroupsResponse, error) {
	logId := getLogId(ctx)
	request := ocloudcbs.NewDescribeDiskStoragePoolGroupsRequest()
	if limit > 0 {
		request.Limit = &limit
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudCbsClient().DescribeDiskStoragePoolGroups(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	return response, nil
}
