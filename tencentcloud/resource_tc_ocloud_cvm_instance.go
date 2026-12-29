package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	ocloudopcvm "terraform-provider-tencentcloudenterprise/sdk/ocloud/opcvm/v20190625"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTencentCloudOcloudCvmInstance() *schema.Resource {
	return &schema.Resource{
		Description: "Provides a resource to manage an Ocloud (underlay/operations-console) CVM instance via OPCVM v2019-06-25.",
		Create:      resourceTencentCloudOcloudCvmInstanceCreate,
		Read:        resourceTencentCloudOcloudCvmInstanceRead,
		Update:      resourceTencentCloudOcloudCvmInstanceUpdate,
		Delete:      resourceTencentCloudOcloudCvmInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instance"); err != nil {
					return nil, err
				}
				return schema.ImportStatePassthrough(d, meta)
			},
		},

		Schema: map[string]*schema.Schema{
			"zone_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Availability zone ID (e.g. `100001`).",
			},
			"image_uuid": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Image UUID from `tencentcloudenterprise_ocloud_cvm_images`.",
			},
			"cpu": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Number of CPU cores.",
			},
			"memory": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Memory size in MB.",
			},
			"instance_name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Display name of the Ocloud CVM instance.",
			},
			"system_disk_type": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "cbsPremium",
				Description: "System disk type (e.g. `cbsPremium`, `cbsssd`, `standard`). Default is `cbsPremium`.",
			},
			"system_disk_size": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Default:     50,
				Description: "System disk size in GB. Default is `50`.",
			},
			"system_disk_encrypt": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Description: "Whether to encrypt the system disk.",
			},
			"system_disk_kms_key_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Custom KMS key ID for system disk encryption.",
			},
			"host_ips": {
				Type:        schema.TypeList,
				Optional:    true,
				ForceNew:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Optional list of target underlay host IPs for placement.",
			},
			"host_type": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional host machine type (e.g. `M10`).",
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Default:     0,
				Description: "Project ID. Default is `0`.",
			},
			"password": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				ForceNew:    true,
				Description: "Login password for the instance.",
			},
			"username": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "root",
				Description: "Login username for the instance. Default is `root`.",
			},
			"custom_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional custom IP address (NFV scenarios only).",
			},
			"nfv_across_node_flag": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional NFV cross-NUMA flag.",
			},
			"data_disks": {
				Type:        schema.TypeList,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional data disks created with the instance.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"disk_type": {
							Type:        schema.TypeString,
							Optional:    true,
							ForceNew:    true,
							Default:     "cbsPremium",
							Description: "Data disk type.",
						},
						"disk_size": {
							Type:        schema.TypeInt,
							Required:    true,
							ForceNew:    true,
							Description: "Data disk size in GB.",
						},
						"delete_with_instance": {
							Type:        schema.TypeBool,
							Optional:    true,
							ForceNew:    true,
							Default:     true,
							Description: "Whether to delete with the instance.",
						},
						"encrypt": {
							Type:        schema.TypeBool,
							Optional:    true,
							ForceNew:    true,
							Description: "Whether to encrypt the data disk.",
						},
						"kms_key_id": {
							Type:        schema.TypeString,
							Optional:    true,
							ForceNew:    true,
							Description: "Custom KMS key ID for encryption.",
						},
						"disk_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Allocated data disk ID.",
						},
						"disk_serial": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Allocated data disk serial.",
						},
					},
				},
			},
			"running_flag": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Desired power state (`true` for running, `false` for stopped). Default is `true`.",
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether to force terminate the instance on delete. Default is `true`.",
			},
			// Computed attributes
			"private_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Private IP address assigned to the instance.",
			},
			"host_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Host server IP running the instance.",
			},
			"status": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Raw OPCVM instance status code (e.g. `3` = running, `20` = stopped).",
			},
			"os_name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Operating system name.",
			},
			"arch": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "CPU architecture.",
			},
			"pool": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Resource pool name.",
			},
			"system_disk_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "System disk ID.",
			},
			"system_disk_serial": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "System disk serial.",
			},
			"create_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Instance creation timestamp.",
			},
			"instance_type": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Assigned instance type string.",
			},
		},
	}
}

func resourceTencentCloudOcloudCvmInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cvm_instance.create")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instance"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	req := ocloudopcvm.NewRunInstancesRequest()
	placement := &ocloudopcvm.Placement{
		ZoneId:    helper.String(d.Get("zone_id").(string)),
		ProjectId: helper.Int64(int64(d.Get("project_id").(int))),
	}
	if v, ok := d.GetOk("host_ips"); ok {
		raw := v.([]interface{})
		ips := make([]*string, 0, len(raw))
		for _, ip := range raw {
			if s, ok := ip.(string); ok && s != "" {
				ips = append(ips, helper.String(s))
			}
		}
		if len(ips) > 0 {
			placement.HostIps = ips
		}
	}
	req.Placement = placement
	req.ImageUuid = helper.String(d.Get("image_uuid").(string))
	req.CPU = helper.Int64(int64(d.Get("cpu").(int)))
	req.Memory = helper.Int64(int64(d.Get("memory").(int)))
	req.InstanceCount = helper.Int64(1)
	req.InstanceName = helper.String(d.Get("instance_name").(string))

	sysDisk := &ocloudopcvm.SystemDisk{
		DiskType: helper.String(d.Get("system_disk_type").(string)),
		DiskSize: helper.Int64(int64(d.Get("system_disk_size").(int))),
	}
	if v, ok := d.GetOkExists("system_disk_encrypt"); ok {
		sysDisk.Encrypt = helper.Bool(v.(bool))
	}
	if v, ok := d.GetOk("system_disk_kms_key_id"); ok {
		sysDisk.KmsKeyId = helper.String(v.(string))
	}
	req.SystemDisk = sysDisk

	if v, ok := d.GetOk("host_type"); ok {
		req.HostType = helper.String(v.(string))
	}
	if v, ok := d.GetOk("custom_ip"); ok {
		req.CustomIP = helper.String(v.(string))
	}
	if v, ok := d.GetOkExists("nfv_across_node_flag"); ok {
		req.NFVAcrossNodeFlag = helper.Bool(v.(bool))
	}
	if v, ok := d.GetOk("password"); ok && v.(string) != "" {
		req.LoginSettings = &ocloudopcvm.LoginSettings{
			Password: helper.String(v.(string)),
			Username: helper.String(d.Get("username").(string)),
		}
	}
	if v, ok := d.GetOk("data_disks"); ok {
		raw := v.([]interface{})
		disks := make([]*ocloudopcvm.DataDisk, 0, len(raw))
		for _, item := range raw {
			m := item.(map[string]interface{})
			dd := &ocloudopcvm.DataDisk{
				DiskType:           helper.String(m["disk_type"].(string)),
				DiskSize:           helper.Int64(int64(m["disk_size"].(int))),
				DeleteWithInstance: helper.Bool(m["delete_with_instance"].(bool)),
			}
			if enc, ok := m["encrypt"].(bool); ok && enc {
				dd.Encrypt = helper.Bool(true)
			}
			if kms, ok := m["kms_key_id"].(string); ok && kms != "" {
				dd.KmsKeyId = helper.String(kms)
			}
			disks = append(disks, dd)
		}
		if len(disks) > 0 {
			req.DataDisks = disks
		}
	}

	var taskId int64
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		id, e := service.RunInstance(ctx, req)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
		}
		taskId = id
		return nil
	})
	if err != nil {
		return err
	}

	instanceId, err := service.WaitTaskSuccess(ctx, taskId, 5*time.Minute)
	if err != nil {
		return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
	}
	if instanceId == "" {
		return fmt.Errorf("RunInstances task %d succeeded but returned empty InstanceId", taskId)
	}

	d.SetId(instanceId)

	// Wait until the instance appears in DescribeInstances and reaches running state.
	err = resource.Retry(3*time.Minute, func() *resource.RetryError {
		inst, e := service.DescribeInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
		}
		if inst == nil {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud CVM instance %s not visible yet", instanceId))
		}
		if inst.Status != nil && *inst.Status != ocloudCvmStatusRunning {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CVM instance %s to reach RUNNING (current status=%d)", instanceId, *inst.Status))
		}
		return nil
	})
	if err != nil {
		return err
	}

	if !d.Get("running_flag").(bool) {
		stopTaskId, err := service.StopInstance(ctx, instanceId, false)
		if err != nil {
			return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
		}
		if stopTaskId > 0 {
			if _, err := service.WaitTaskSuccess(ctx, stopTaskId, 3*time.Minute); err != nil {
				return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
			}
		}
	}

	return resourceTencentCloudOcloudCvmInstanceRead(d, meta)
}

func resourceTencentCloudOcloudCvmInstanceRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cvm_instance.read")()
	defer inconsistentCheck(d, meta)()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instance"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	instanceId := d.Id()
	var inst *ocloudopcvm.Instance
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
		}
		inst = res
		return nil
	})
	if err != nil {
		return err
	}
	if inst == nil {
		d.SetId("")
		return nil
	}

	if inst.ZoneId != nil {
		_ = d.Set("zone_id", strconv.FormatInt(*inst.ZoneId, 10))
	}
	if inst.CPU != nil {
		_ = d.Set("cpu", normalizeOcloudCvmCpu(*inst.CPU))
	}
	if inst.Memory != nil {
		_ = d.Set("memory", int(*inst.Memory))
	}
	if inst.InstanceName != nil {
		_ = d.Set("instance_name", *inst.InstanceName)
	}
	if inst.PrivateIpAddress != nil {
		_ = d.Set("private_ip", *inst.PrivateIpAddress)
	}
	if inst.HostIp != nil {
		_ = d.Set("host_ip", *inst.HostIp)
	}
	if inst.Status != nil {
		_ = d.Set("status", int(*inst.Status))
		_ = d.Set("running_flag", *inst.Status == ocloudCvmStatusRunning)
	}
	if inst.OsName != nil {
		_ = d.Set("os_name", *inst.OsName)
	}
	if inst.Arch != nil {
		_ = d.Set("arch", *inst.Arch)
	}
	if inst.Pool != nil {
		_ = d.Set("pool", *inst.Pool)
	}
	if inst.CreateTime != nil {
		_ = d.Set("create_time", *inst.CreateTime)
	}
	if inst.InstanceType != nil {
		_ = d.Set("instance_type", *inst.InstanceType)
	}
	if inst.SystemDisk != nil {
		if inst.SystemDisk.DiskType != nil {
			_ = d.Set("system_disk_type", *inst.SystemDisk.DiskType)
		}
		if inst.SystemDisk.DiskSize != nil {
			_ = d.Set("system_disk_size", int(*inst.SystemDisk.DiskSize))
		}
		if inst.SystemDisk.DiskId != nil {
			_ = d.Set("system_disk_id", *inst.SystemDisk.DiskId)
		}
		if inst.SystemDisk.DiskSerial != nil {
			_ = d.Set("system_disk_serial", *inst.SystemDisk.DiskSerial)
		}
		if inst.SystemDisk.ImageUuid != nil && *inst.SystemDisk.ImageUuid != "" {
			_ = d.Set("image_uuid", *inst.SystemDisk.ImageUuid)
		}
	}
	if len(inst.DataDisks) > 0 {
		// Only populate computed disk_id/disk_serial on matching configured data_disks if lengths align.
		existing, _ := d.Get("data_disks").([]interface{})
		if len(existing) == len(inst.DataDisks) {
			updated := make([]map[string]interface{}, 0, len(inst.DataDisks))
			for idx, dd := range inst.DataDisks {
				m := existing[idx].(map[string]interface{})
				out := map[string]interface{}{
					"disk_type":            m["disk_type"],
					"disk_size":            m["disk_size"],
					"delete_with_instance": m["delete_with_instance"],
					"encrypt":              m["encrypt"],
					"kms_key_id":           m["kms_key_id"],
				}
				if dd != nil {
					if dd.DiskType != nil {
						out["disk_type"] = *dd.DiskType
					}
					if dd.DiskSize != nil {
						out["disk_size"] = int(*dd.DiskSize)
					}
					if dd.DiskId != nil {
						out["disk_id"] = *dd.DiskId
					}
					if dd.DiskSerial != nil {
						out["disk_serial"] = *dd.DiskSerial
					}
				}
				updated = append(updated, out)
			}
			_ = d.Set("data_disks", updated)
		}
	}
	return nil
}

func resourceTencentCloudOcloudCvmInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cvm_instance.update")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instance"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}
	instanceId := d.Id()

	if d.HasChange("instance_name") {
		newName := d.Get("instance_name").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyInstanceName(ctx, instanceId, newName); e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
			}
			return nil
		})
		if err != nil {
			return err
		}
		err = resource.Retry(60*time.Second, func() *resource.RetryError {
			inst, e := service.DescribeInstanceById(ctx, instanceId)
			if e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
			}
			if inst == nil || inst.InstanceName == nil || *inst.InstanceName != newName {
				time.Sleep(2 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for ocloud CVM %s name to become %q", instanceId, newName))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	needRestart := false
	if d.HasChange("cpu") || d.HasChange("memory") {
		cpu := uint64(d.Get("cpu").(int))
		mem := uint64(d.Get("memory").(int))
		taskId, err := service.UpgradeInstance(ctx, instanceId, cpu, mem)
		if err != nil {
			// If instance must be stopped before upgrade, try stop -> upgrade -> restore running state.
			inst, getErr := service.DescribeInstanceById(ctx, instanceId)
			if getErr == nil && inst != nil && inst.Status != nil && *inst.Status == ocloudCvmStatusRunning {
				log.Printf("[DEBUG]%s UpgradeInstance failed while running (%v), stopping %s first", logId, err, instanceId)
				stopTaskId, stopErr := service.StopInstance(ctx, instanceId, false)
				if stopErr != nil {
					return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", stopErr)
				}
				if stopTaskId > 0 {
					if _, waitErr := service.WaitTaskSuccess(ctx, stopTaskId, 3*time.Minute); waitErr != nil {
						return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", waitErr)
					}
				}
				taskId, err = service.UpgradeInstance(ctx, instanceId, cpu, mem)
				if err != nil {
					return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
				}
				needRestart = d.Get("running_flag").(bool)
			} else {
				return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
			}
		}
		if taskId > 0 {
			if _, err := service.WaitTaskSuccess(ctx, taskId, 5*time.Minute); err != nil {
				return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
			}
		}
	}

	if d.HasChange("running_flag") || needRestart {
		wantRunning := d.Get("running_flag").(bool)
		var taskId int64
		var err error
		if wantRunning {
			taskId, err = service.StartInstance(ctx, instanceId)
		} else {
			taskId, err = service.StopInstance(ctx, instanceId, false)
		}
		if err != nil {
			return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
		}
		if taskId > 0 {
			if _, err := service.WaitTaskSuccess(ctx, taskId, 3*time.Minute); err != nil {
				return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
			}
		}
	}

	return resourceTencentCloudOcloudCvmInstanceRead(d, meta)
}

func resourceTencentCloudOcloudCvmInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cvm_instance.delete")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instance"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	instanceId := d.Id()
	forceDelete := d.Get("force_delete").(bool)

	var taskId int64
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		id, e := service.TerminateInstance(ctx, instanceId, forceDelete)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
		}
		taskId = id
		return nil
	})
	if err != nil {
		return err
	}

	if taskId > 0 {
		if _, err := service.WaitTaskSuccess(ctx, taskId, 5*time.Minute); err != nil {
			return wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", err)
		}
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		inst, e := service.DescribeInstanceById(ctx, instanceId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instance", e))
		}
		if inst != nil {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CVM instance %s termination", instanceId))
		}
		return nil
	})
	return err
}
