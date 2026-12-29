package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	ocloudopcvm "terraform-provider-tencentcloudenterprise/sdk/ocloud/opcvm/v20190625"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"terraform-provider-tencentcloudenterprise/tencentcloud/ratelimit"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

const (
	ocloudCvmStatusRunning = int64(3)
	ocloudCvmStatusStopped = int64(20)
)

type OcloudCvmService struct {
	client *connectivity.TencentCloudClient
}

// normalizeOcloudCvmCpu converts OPCVM centi-core values (e.g. 400 -> 4) to cores.
func normalizeOcloudCvmCpu(raw int64) int {
	if raw >= 100 && raw%100 == 0 {
		return int(raw / 100)
	}
	return int(raw)
}

func (me *OcloudCvmService) RunInstance(ctx context.Context, request *ocloudopcvm.RunInstancesRequest) (int64, error) {
	logId := getLogId(ctx)
	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().RunInstances(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return 0, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || response.Response.TaskId == nil || response.Response.TaskId.Int64() == 0 {
		return 0, fmt.Errorf("RunInstances returned empty or zero TaskId")
	}
	return response.Response.TaskId.Int64(), nil
}

func (me *OcloudCvmService) WaitTaskSuccess(ctx context.Context, taskId int64, timeout time.Duration) (string, error) {
	logId := getLogId(ctx)
	var instanceId string
	err := resource.Retry(timeout, func() *resource.RetryError {
		req := ocloudopcvm.NewDescribeTasksRequest()
		req.TaskIds = []*int64{&taskId}

		ratelimit.Check(req.GetAction())
		resp, e := me.client.UseOcloudOpcvmClient().DescribeTasks(req)
		if e != nil {
			return retryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] taskId=%d resp=%s\n", logId, req.GetAction(), taskId, resp.ToJsonString())
		if resp == nil || resp.Response == nil || len(resp.Response.TaskSet) == 0 {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud OPCVM task %d not visible yet", taskId))
		}
		for _, task := range resp.Response.TaskSet {
			if task == nil || len(task.TaskInfo) == 0 {
				continue
			}
			for _, info := range task.TaskInfo {
				if info == nil {
					continue
				}
				status := ""
				if info.TaskStatus != nil {
					status = strings.ToUpper(strings.TrimSpace(*info.TaskStatus))
				}
				switch status {
				case "SUCCESS":
					if info.InstanceId != nil && *info.InstanceId != "" {
						instanceId = *info.InstanceId
					}
					return nil
				case "FAIL", "FAILED":
					return resource.NonRetryableError(fmt.Errorf("ocloud OPCVM task %d failed (instance=%s)", taskId, helper.PString(info.InstanceId)))
				default:
					time.Sleep(3 * time.Second)
					return resource.RetryableError(fmt.Errorf("ocloud OPCVM task %d status=%s", taskId, status))
				}
			}
		}
		time.Sleep(3 * time.Second)
		return resource.RetryableError(fmt.Errorf("ocloud OPCVM task %d has no task info yet", taskId))
	})
	return instanceId, err
}

func (me *OcloudCvmService) DescribeInstanceById(ctx context.Context, instanceId string) (*ocloudopcvm.Instance, error) {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewDescribeInstancesRequest()
	request.Limit = helper.Uint64(10)
	// "uuid" is the exact OPCVM filter name for InstanceId lookup.
	request.Filters = []*ocloudopcvm.Filter{
		{
			Name:   helper.String("uuid"),
			Values: []*string{helper.String(instanceId)},
		},
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().DescribeInstances(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	if response == nil || response.Response == nil || len(response.Response.InstanceSet) == 0 {
		return nil, nil
	}
	for _, inst := range response.Response.InstanceSet {
		if inst == nil || inst.InstanceId == nil || *inst.InstanceId != instanceId {
			continue
		}
		return inst, nil
	}
	return nil, nil
}

func (me *OcloudCvmService) DescribeInstancesByFilter(ctx context.Context, instanceId, instanceName, netVersion, zoneId, hostIp string) ([]*ocloudopcvm.Instance, error) {
	logId := getLogId(ctx)
	var result []*ocloudopcvm.Instance

	if instanceId != "" {
		inst, err := me.DescribeInstanceById(ctx, instanceId)
		if err != nil {
			return nil, err
		}
		if inst == nil {
			return result, nil
		}
		if instanceName != "" && (inst.InstanceName == nil || !strings.Contains(*inst.InstanceName, instanceName)) {
			return result, nil
		}
		if zoneId != "" && (inst.ZoneId == nil || strconv.FormatInt(*inst.ZoneId, 10) != zoneId) {
			return result, nil
		}
		if hostIp != "" && (inst.HostIp == nil || *inst.HostIp != hostIp) {
			return result, nil
		}
		return append(result, inst), nil
	}

	var offset uint64 = 0
	var limit uint64 = 100
	for {
		request := ocloudopcvm.NewDescribeInstancesRequest()
		request.Offset = &offset
		request.Limit = &limit

		var filters []*ocloudopcvm.Filter
		if instanceName != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("instance-name"),
				Values: []*string{helper.String(instanceName)},
			})
		}
		if netVersion != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("net-version-list"),
				Values: []*string{helper.String(netVersion)},
			})
		}
		if zoneId != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("zone-id-list"),
				Values: []*string{helper.String(zoneId)},
			})
		}
		if hostIp != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("host-ip-list"),
				Values: []*string{helper.String(hostIp)},
			})
		}
		if len(filters) > 0 {
			request.Filters = filters
		}

		ratelimit.Check(request.GetAction())
		response, err := me.client.UseOcloudOpcvmClient().DescribeInstances(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return nil, err
		}
		if response == nil || response.Response == nil || len(response.Response.InstanceSet) == 0 {
			break
		}
		for _, inst := range response.Response.InstanceSet {
			if inst == nil {
				continue
			}
			result = append(result, inst)
		}
		if uint64(len(response.Response.InstanceSet)) < limit {
			break
		}
		offset += limit
	}
	return result, nil
}

func (me *OcloudCvmService) ModifyInstanceName(ctx context.Context, instanceId, name string) error {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewModifyInstancesAttributeRequest()
	request.InstanceIds = []*string{helper.String(instanceId)}
	request.InstanceName = helper.String(name)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().ModifyInstancesAttribute(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	if response != nil && response.Response != nil && len(response.Response.FailList) > 0 {
		return fmt.Errorf("ModifyInstancesAttribute failed for instance %s", instanceId)
	}
	return nil
}

func (me *OcloudCvmService) UpgradeInstance(ctx context.Context, instanceId string, cpu, memory uint64) (int64, error) {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewUpgradeInstanceRequest()
	request.InstanceId = helper.String(instanceId)
	if cpu > 0 {
		request.CPU = helper.Uint64(cpu)
	}
	if memory > 0 {
		request.Memory = helper.Uint64(memory)
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().UpgradeInstance(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return 0, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	if response == nil || response.Response == nil || response.Response.TaskId == nil {
		return 0, nil
	}
	return response.Response.TaskId.Int64(), nil
}

func (me *OcloudCvmService) StartInstance(ctx context.Context, instanceId string) (int64, error) {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewStartInstancesRequest()
	request.InstanceIds = []*string{helper.String(instanceId)}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().StartInstances(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return 0, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	if response == nil || response.Response == nil || response.Response.TaskId == nil {
		return 0, nil
	}
	return response.Response.TaskId.Int64(), nil
}

func (me *OcloudCvmService) StopInstance(ctx context.Context, instanceId string, forceStop bool) (int64, error) {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewStopInstancesRequest()
	request.InstanceIds = []*string{helper.String(instanceId)}
	request.ForceStop = helper.Bool(forceStop)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().StopInstances(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return 0, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	if response == nil || response.Response == nil || response.Response.TaskId == nil {
		return 0, nil
	}
	return response.Response.TaskId.Int64(), nil
}

func (me *OcloudCvmService) TerminateInstance(ctx context.Context, instanceId string, forceStop bool) (int64, error) {
	logId := getLogId(ctx)
	request := ocloudopcvm.NewTerminateInstancesRequest()
	request.InstanceIds = []*string{helper.String(instanceId)}
	request.ForceStop = helper.Bool(forceStop)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseOcloudOpcvmClient().TerminateInstances(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return 0, err
	}
	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
	if response == nil || response.Response == nil || response.Response.TaskId == nil {
		return 0, nil
	}
	return response.Response.TaskId.Int64(), nil
}

func (me *OcloudCvmService) DescribeImagesByFilter(ctx context.Context, imageUuid, imageId, imageType, resourceType, osName string) ([]*ocloudopcvm.Image, error) {
	logId := getLogId(ctx)
	var result []*ocloudopcvm.Image
	var offset int64 = 0
	var limit int64 = 100

	for {
		request := ocloudopcvm.NewDescribeImagesRequest()
		request.Offset = &offset
		request.Limit = &limit
		if imageType != "" {
			request.ImageType = helper.String(imageType)
		}
		if resourceType != "" {
			request.ResourceType = helper.String(resourceType)
		}
		var filters []*ocloudopcvm.Filter
		if imageUuid != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("image-uuid-list"),
				Values: []*string{helper.String(imageUuid)},
			})
		}
		if imageId != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("image-id-list"),
				Values: []*string{helper.String(imageId)},
			})
		}
		if len(filters) > 0 {
			request.Filters = filters
		}

		ratelimit.Check(request.GetAction())
		response, err := me.client.UseOcloudOpcvmClient().DescribeImages(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return nil, err
		}
		if response == nil || response.Response == nil || len(response.Response.ImageSet) == 0 {
			break
		}
		for _, img := range response.Response.ImageSet {
			if img == nil {
				continue
			}
			if osName != "" && (img.OsName == nil || !strings.Contains(strings.ToLower(*img.OsName), strings.ToLower(osName))) {
				continue
			}
			result = append(result, img)
		}
		if int64(len(response.Response.ImageSet)) < limit {
			break
		}
		offset += limit
	}
	return result, nil
}

func (me *OcloudCvmService) DescribeHostsByFilter(ctx context.Context, zoneId, netVersion, hostIp, soldPool string) ([]*ocloudopcvm.HostItem, error) {
	logId := getLogId(ctx)
	var result []*ocloudopcvm.HostItem
	var offset int64 = 0
	var limit int64 = 100

	for {
		request := ocloudopcvm.NewDescribeHostsRequest()
		request.Offset = &offset
		request.Limit = &limit

		var filters []*ocloudopcvm.Filter
		if zoneId != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("zone-id-list"),
				Values: []*string{helper.String(zoneId)},
			})
		}
		if netVersion != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("net-version-list"),
				Values: []*string{helper.String(netVersion)},
			})
		}
		if hostIp != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("host-ip-list"),
				Values: []*string{helper.String(hostIp)},
			})
		}
		if soldPool != "" {
			filters = append(filters, &ocloudopcvm.Filter{
				Name:   helper.String("sold-pool-list"),
				Values: []*string{helper.String(soldPool)},
			})
		}
		if len(filters) > 0 {
			request.Filters = filters
		}

		ratelimit.Check(request.GetAction())
		response, err := me.client.UseOcloudOpcvmClient().DescribeHosts(request)
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), err.Error())
			return nil, err
		}
		if response == nil || response.Response == nil || len(response.Response.HostItem) == 0 {
			break
		}
		for _, h := range response.Response.HostItem {
			if h == nil {
				continue
			}
			result = append(result, h)
		}
		if int64(len(response.Response.HostItem)) < limit {
			break
		}
		offset += limit
	}
	return result, nil
}
