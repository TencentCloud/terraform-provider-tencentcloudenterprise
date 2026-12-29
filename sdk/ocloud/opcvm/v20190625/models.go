// Ocloud OPCVM (v2019-06-25) SDK models for operations-console (underlay) CVM APIs.

package v20190625

import (
	"encoding/json"
	"strconv"
	"strings"

	tchttp "terraform-provider-tencentcloudenterprise/sdk/common/http"
)

var _ = tchttp.POST
var _ = json.Marshal

// FlexInt64 unmarshals JSON numbers or quoted numeric strings into int64.
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		s = strings.Trim(s, "\"")
		if s == "" {
			*f = 0
			return nil
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexInt64(v)
	return nil
}

func (f FlexInt64) Int64() int64 {
	return int64(f)
}

type Filter struct {
	Name   *string   `json:"Name,omitempty" name:"Name"`
	Values []*string `json:"Values,omitempty" name:"Values"`
}

type Placement struct {
	ZoneId    *string   `json:"ZoneId,omitempty" name:"ZoneId"`
	Zone      *string   `json:"Zone,omitempty" name:"Zone"`
	ProjectId *int64    `json:"ProjectId,omitempty" name:"ProjectId"`
	HostIps   []*string `json:"HostIps,omitempty" name:"HostIps"`
}

type SystemDisk struct {
	DiskType              *string `json:"DiskType,omitempty" name:"DiskType"`
	DiskId                *string `json:"DiskId,omitempty" name:"DiskId"`
	DiskSize              *int64  `json:"DiskSize,omitempty" name:"DiskSize"`
	DiskSerial            *string `json:"DiskSerial,omitempty" name:"DiskSerial"`
	ImageUuid             *string `json:"ImageUuid,omitempty" name:"ImageUuid"`
	ThroughputPerformance *uint64 `json:"ThroughputPerformance,omitempty" name:"ThroughputPerformance"`
	CdcId                 *string `json:"CdcId,omitempty" name:"CdcId"`
	Encrypt               *bool   `json:"Encrypt,omitempty" name:"Encrypt"`
	KmsKeyId              *string `json:"KmsKeyId,omitempty" name:"KmsKeyId"`
}

type DataDisk struct {
	DiskType              *string `json:"DiskType,omitempty" name:"DiskType"`
	DiskId                *string `json:"DiskId,omitempty" name:"DiskId"`
	DiskSize              *int64  `json:"DiskSize,omitempty" name:"DiskSize"`
	DiskSerial            *string `json:"DiskSerial,omitempty" name:"DiskSerial"`
	ThroughputPerformance *uint64 `json:"ThroughputPerformance,omitempty" name:"ThroughputPerformance"`
	CdcId                 *string `json:"CdcId,omitempty" name:"CdcId"`
	DeleteWithInstance    *bool   `json:"DeleteWithInstance,omitempty" name:"DeleteWithInstance"`
	Encrypt               *bool   `json:"Encrypt,omitempty" name:"Encrypt"`
	KmsKeyId              *string `json:"KmsKeyId,omitempty" name:"KmsKeyId"`
}

type LoginSettings struct {
	Password *string   `json:"Password,omitempty" name:"Password"`
	Username *string   `json:"Username,omitempty" name:"Username"`
	KeyIds   []*string `json:"KeyIds,omitempty" name:"KeyIds"`
}

type Instance struct {
	VmParams              []*string   `json:"VmParams,omitempty" name:"VmParams"`
	CPU                   *int64      `json:"CPU,omitempty" name:"CPU"`
	Arch                  *string     `json:"Arch,omitempty" name:"Arch"`
	Memory                *int64      `json:"Memory,omitempty" name:"Memory"`
	InstanceName          *string     `json:"InstanceName,omitempty" name:"InstanceName"`
	Status                *int64      `json:"Status,omitempty" name:"Status"`
	PrivateIpAddress      *string     `json:"PrivateIpAddress,omitempty" name:"PrivateIpAddress"`
	HostIp                *string     `json:"HostIp,omitempty" name:"HostIp"`
	ModuleId              *int64      `json:"ModuleId,omitempty" name:"ModuleId"`
	NetworkDeviceId       *string     `json:"NetworkDeviceId,omitempty" name:"NetworkDeviceId"`
	Asset                 *string     `json:"Asset,omitempty" name:"Asset"`
	ZoneId                *int64      `json:"ZoneId,omitempty" name:"ZoneId"`
	OsName                *string     `json:"OsName,omitempty" name:"OsName"`
	InstanceId            *string     `json:"InstanceId,omitempty" name:"InstanceId"`
	Owner                 *string     `json:"Owner,omitempty" name:"Owner"`
	CreateTime            *string     `json:"CreateTime,omitempty" name:"CreateTime"`
	CreateTimeIso         *string     `json:"CreateTimeIso,omitempty" name:"CreateTimeIso"`
	FinishTime            *string     `json:"FinishTime,omitempty" name:"FinishTime"`
	FinishTimeIso         *string     `json:"FinishTimeIso,omitempty" name:"FinishTimeIso"`
	VirtualPrivateCloudId *int64      `json:"VirtualPrivateCloudId,omitempty" name:"VirtualPrivateCloudId"`
	DeviceId              *int64      `json:"DeviceId,omitempty" name:"DeviceId"`
	DataDisks             []*DataDisk `json:"DataDisks,omitempty" name:"DataDisks"`
	SystemDisk            *SystemDisk `json:"SystemDisk,omitempty" name:"SystemDisk"`
	NodeQuota             []*uint64   `json:"NodeQuota,omitempty" name:"NodeQuota"`
	ImageName             *string     `json:"ImageName,omitempty" name:"ImageName"`
	OperatorUin           *string     `json:"OperatorUin,omitempty" name:"OperatorUin"`
	UnImgId               *string     `json:"UnImgId,omitempty" name:"UnImgId"`
	DedicatedClusterId    *string     `json:"DedicatedClusterId,omitempty" name:"DedicatedClusterId"`
	Pool                  *string     `json:"Pool,omitempty" name:"Pool"`
	InstanceType          *string     `json:"InstanceType,omitempty" name:"InstanceType"`
}

type TaskInfo struct {
	InstanceId *string `json:"InstanceId,omitempty" name:"InstanceId"`
	TaskStatus *string `json:"TaskStatus,omitempty" name:"TaskStatus"`
}

type Task struct {
	TaskId   *FlexInt64  `json:"TaskId,omitempty" name:"TaskId"`
	TaskInfo []*TaskInfo `json:"TaskInfo,omitempty" name:"TaskInfo"`
}

type Image struct {
	ImageId          *string  `json:"ImageId,omitempty" name:"ImageId"`
	OsName           *string  `json:"OsName,omitempty" name:"OsName"`
	ResourceType     *string  `json:"ResourceType,omitempty" name:"ResourceType"`
	ImageClass       *string  `json:"ImageClass,omitempty" name:"ImageClass"`
	ImageSize        *float64 `json:"ImageSize,omitempty" name:"ImageSize"`
	OsKey            *string  `json:"OsKey,omitempty" name:"OsKey"`
	ImageType        *string  `json:"ImageType,omitempty" name:"ImageType"`
	CreatedTime      *string  `json:"CreatedTime,omitempty" name:"CreatedTime"`
	CreatedTimeIso   *string  `json:"CreatedTimeIso,omitempty" name:"CreatedTimeIso"`
	ImageState       *string  `json:"ImageState,omitempty" name:"ImageState"`
	ImageSource      *string  `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageName        *string  `json:"ImageName,omitempty" name:"ImageName"`
	Platform         *string  `json:"Platform,omitempty" name:"Platform"`
	Architecture     *string  `json:"Architecture,omitempty" name:"Architecture"`
	ImageUuid        *string  `json:"ImageUuid,omitempty" name:"ImageUuid"`
	Owner            *string  `json:"Owner,omitempty" name:"Owner"`
	ImageDescription *string  `json:"ImageDescription,omitempty" name:"ImageDescription"`
	ImgCapacitySize  *uint64  `json:"ImgCapacitySize,omitempty" name:"ImgCapacitySize"`
	ImgFullSize      *float64 `json:"ImgFullSize,omitempty" name:"ImgFullSize"`
	InstanceNumber   *uint64  `json:"InstanceNumber,omitempty" name:"InstanceNumber"`
}

type HostResource struct {
	CpuTotal           *int64 `json:"CpuTotal,omitempty" name:"CpuTotal"`
	CpuAvailable       *int64 `json:"CpuAvailable,omitempty" name:"CpuAvailable"`
	CpuOrigin          *int64 `json:"CpuOrigin,omitempty" name:"CpuOrigin"`
	MemoryTotal        *int64 `json:"MemoryTotal,omitempty" name:"MemoryTotal"`
	MemoryAvailable    *int64 `json:"MemoryAvailable,omitempty" name:"MemoryAvailable"`
	DiskTotal          *int64 `json:"DiskTotal,omitempty" name:"DiskTotal"`
	DiskAvailable      *int64 `json:"DiskAvailable,omitempty" name:"DiskAvailable"`
	NodeQuotaAvailable []*int64 `json:"NodeQuotaAvailable,omitempty" name:"NodeQuotaAvailable"`
	NodeQuotaTotal     []*int64 `json:"NodeQuotaTotal,omitempty" name:"NodeQuotaTotal"`
}

type HostItem struct {
	HostResource       *HostResource `json:"HostResource,omitempty" name:"HostResource"`
	HostAsset          *string       `json:"HostAsset,omitempty" name:"HostAsset"`
	HostIp             *string       `json:"HostIp,omitempty" name:"HostIp"`
	IsExclusiveHost    *bool         `json:"IsExclusiveHost,omitempty" name:"IsExclusiveHost"`
	ExclusiveHostOwner *string       `json:"ExclusiveHostOwner,omitempty" name:"ExclusiveHostOwner"`
	IsOnline           *bool         `json:"IsOnline,omitempty" name:"IsOnline"`
	Pool               *string       `json:"Pool,omitempty" name:"Pool"`
	NetworkDeviceId    *string       `json:"NetworkDeviceId,omitempty" name:"NetworkDeviceId"`
	HostType           *string       `json:"HostType,omitempty" name:"HostType"`
	NetworkType        *string       `json:"NetworkType,omitempty" name:"NetworkType"`
	HeartBeat          *string       `json:"HeartBeat,omitempty" name:"HeartBeat"`
	ZoneId             *int64        `json:"ZoneId,omitempty" name:"ZoneId"`
	HostStatus         *string       `json:"HostStatus,omitempty" name:"HostStatus"`
	SoldPoolName       *string       `json:"SoldPoolName,omitempty" name:"SoldPoolName"`
	Arch               *string       `json:"Arch,omitempty" name:"Arch"`
	HostHypervisor     *string       `json:"HostHypervisor,omitempty" name:"HostHypervisor"`
	HostState          *string       `json:"HostState,omitempty" name:"HostState"`
	DedicatedClusterId *string       `json:"DedicatedClusterId,omitempty" name:"DedicatedClusterId"`
	HostUuid           *string       `json:"HostUuid,omitempty" name:"HostUuid"`
	CpuModel           *string       `json:"CpuModel,omitempty" name:"CpuModel"`
}

// RunInstances

type RunInstancesRequest struct {
	*tchttp.BaseRequest
	Placement         *Placement     `json:"Placement,omitempty" name:"Placement"`
	ImageUuid         *string        `json:"ImageUuid,omitempty" name:"ImageUuid"`
	SystemDisk        *SystemDisk    `json:"SystemDisk,omitempty" name:"SystemDisk"`
	DataDisks         []*DataDisk    `json:"DataDisks,omitempty" name:"DataDisks"`
	InstanceCount     *int64         `json:"InstanceCount,omitempty" name:"InstanceCount"`
	InstanceName      *string        `json:"InstanceName,omitempty" name:"InstanceName"`
	LoginSettings     *LoginSettings `json:"LoginSettings,omitempty" name:"LoginSettings"`
	CPU               *int64         `json:"CPU,omitempty" name:"CPU"`
	Memory            *int64         `json:"Memory,omitempty" name:"Memory"`
	HostType          *string        `json:"HostType,omitempty" name:"HostType"`
	NFVAcrossNodeFlag *bool          `json:"NFVAcrossNodeFlag,omitempty" name:"NFVAcrossNodeFlag"`
	CustomIP          *string        `json:"CustomIP,omitempty" name:"CustomIP"`
}

func (r *RunInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RunInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RunInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *RunInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RunInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// DescribeInstances

type DescribeInstancesRequest struct {
	*tchttp.BaseRequest
	Filters []*Filter `json:"Filters,omitempty" name:"Filters"`
	Offset  *uint64   `json:"Offset,omitempty" name:"Offset"`
	Limit   *uint64   `json:"Limit,omitempty" name:"Limit"`
}

func (r *DescribeInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TotalCount  *uint64     `json:"TotalCount,omitempty" name:"TotalCount"`
		InstanceSet []*Instance `json:"InstanceSet,omitempty" name:"InstanceSet"`
		RequestId   *string     `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// ModifyInstancesAttribute

type ModifyInstancesAttributeRequest struct {
	*tchttp.BaseRequest
	InstanceIds  []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
	InstanceName *string   `json:"InstanceName,omitempty" name:"InstanceName"`
}

func (r *ModifyInstancesAttributeRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyInstancesAttributeRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyInstancesAttributeResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TotalCount  *int64    `json:"TotalCount,omitempty" name:"TotalCount"`
		SuccessList []*string `json:"SuccessList,omitempty" name:"SuccessList"`
		FailList    []*string `json:"FailList,omitempty" name:"FailList"`
		RequestId   *string   `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ModifyInstancesAttributeResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyInstancesAttributeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// UpgradeInstance

type UpgradeInstanceRequest struct {
	*tchttp.BaseRequest
	InstanceId *string `json:"InstanceId,omitempty" name:"InstanceId"`
	CPU        *uint64 `json:"CPU,omitempty" name:"CPU"`
	Memory     *uint64 `json:"Memory,omitempty" name:"Memory"`
	DiskSize   *uint64 `json:"DiskSize,omitempty" name:"DiskSize"`
}

func (r *UpgradeInstanceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpgradeInstanceRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpgradeInstanceResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpgradeInstanceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpgradeInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// StartInstances

type StartInstancesRequest struct {
	*tchttp.BaseRequest
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
}

func (r *StartInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *StartInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// StopInstances

type StopInstancesRequest struct {
	*tchttp.BaseRequest
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
	ForceStop   *bool     `json:"ForceStop,omitempty" name:"ForceStop"`
}

func (r *StopInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *StopInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// RebootInstances

type RebootInstancesRequest struct {
	*tchttp.BaseRequest
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
	ForceReboot *bool     `json:"ForceReboot,omitempty" name:"ForceReboot"`
}

func (r *RebootInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RebootInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RebootInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *RebootInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RebootInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// TerminateInstances

type TerminateInstancesRequest struct {
	*tchttp.BaseRequest
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
	ForceStop   *bool     `json:"ForceStop,omitempty" name:"ForceStop"`
}

func (r *TerminateInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *TerminateInstancesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type TerminateInstancesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *TerminateInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *TerminateInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// ResetInstancesPassword

type ResetInstancesPasswordRequest struct {
	*tchttp.BaseRequest
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
	Password    *string   `json:"Password,omitempty" name:"Password"`
	Username    *string   `json:"Username,omitempty" name:"Username"`
}

func (r *ResetInstancesPasswordRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ResetInstancesPasswordRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResetInstancesPasswordResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TaskId    *FlexInt64 `json:"TaskId,omitempty" name:"TaskId"`
		RequestId *string    `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ResetInstancesPasswordResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ResetInstancesPasswordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// DescribeTasks

type DescribeTasksRequest struct {
	*tchttp.BaseRequest
	TaskIds []*int64 `json:"TaskIds,omitempty" name:"TaskIds"`
}

func (r *DescribeTasksRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTasksRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTasksResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Total     *int64  `json:"Total,omitempty" name:"Total"`
		TaskSet   []*Task `json:"TaskSet,omitempty" name:"TaskSet"`
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeTasksResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// DescribeImages

type DescribeImagesRequest struct {
	*tchttp.BaseRequest
	Filters       []*Filter `json:"Filters,omitempty" name:"Filters"`
	ImageType     *string   `json:"ImageType,omitempty" name:"ImageType"`
	Offset        *int64    `json:"Offset,omitempty" name:"Offset"`
	Limit         *int64    `json:"Limit,omitempty" name:"Limit"`
	ResourceType  *string   `json:"ResourceType,omitempty" name:"ResourceType"`
	IsShowOffline *bool     `json:"IsShowOffline,omitempty" name:"IsShowOffline"`
}

func (r *DescribeImagesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeImagesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeImagesResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		TotalCount *int64   `json:"TotalCount,omitempty" name:"TotalCount"`
		ImageSet   []*Image `json:"ImageSet,omitempty" name:"ImageSet"`
		RequestId  *string  `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeImagesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeImagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// DescribeHosts

type DescribeHostsRequest struct {
	*tchttp.BaseRequest
	Filters []*Filter `json:"Filters,omitempty" name:"Filters"`
	Offset  *int64    `json:"Offset,omitempty" name:"Offset"`
	Limit   *int64    `json:"Limit,omitempty" name:"Limit"`
}

func (r *DescribeHostsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeHostsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeHostsResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Total     *int64      `json:"Total,omitempty" name:"Total"`
		HostItem  []*HostItem `json:"HostItem,omitempty" name:"HostItem"`
		RequestId *string     `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeHostsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeHostsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}
