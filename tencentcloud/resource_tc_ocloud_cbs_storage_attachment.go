package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTencentCloudOcloudCbsStorageAttachment() *schema.Resource {
	return &schema.Resource{
		Description: "Provides a resource to attach an Ocloud (underlay) CBS storage disk to an instance.",
		Create:      resourceTencentCloudOcloudCbsStorageAttachmentCreate,
		Read:        resourceTencentCloudOcloudCbsStorageAttachmentRead,
		Update:      resourceTencentCloudOcloudCbsStorageAttachmentUpdate,
		Delete:      resourceTencentCloudOcloudCbsStorageAttachmentDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment"); err != nil {
					return nil, err
				}
				return schema.ImportStatePassthrough(d, meta)
			},
		},

		Schema: map[string]*schema.Schema{
			"storage_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "ID of the Ocloud CBS disk to attach.",
			},
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "ID (UUID for `RAW_CVM`) of the instance to attach the disk to.",
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "RAW_CVM",
				ValidateFunc: validateAllowedStringValue([]string{"RAW_CVM", "CVM", "HOST"}),
				Description:  "Target instance type. Valid values: `RAW_CVM` (default, Ocloud CVM), `CVM`, `HOST`.",
			},
			"delete_with_instance": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Default:     false,
				Description: "Whether to delete the disk when the attached instance is terminated. Default is `false`.",
			},
			"force_detach": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Whether to force detach the disk (applicable to physical hosts). Default is `false`.",
			},
		},
	}
}

func ocloudDiskAttachedToInstance(disk *ocloudcbs.Disk, instanceId string) bool {
	if disk == nil || disk.Attached == nil || !*disk.Attached {
		return false
	}
	if disk.InstanceId != nil && *disk.InstanceId == instanceId {
		return true
	}
	if disk.InstanceUuid != nil && *disk.InstanceUuid == instanceId {
		return true
	}
	return false
}

func resourceTencentCloudOcloudCbsStorageAttachmentCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage_attachment.create")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	storageId := d.Get("storage_id").(string)
	instanceId := d.Get("instance_id").(string)
	instanceType := d.Get("instance_type").(string)
	deleteWithInstance := d.Get("delete_with_instance").(bool)

	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.AttachDisk(ctx, storageId, instanceId, instanceType, deleteWithInstance); e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(storageId + FILED_SP + instanceId)

	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
		disk, e := service.DescribeDiskById(ctx, storageId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		if !ocloudDiskAttachedToInstance(disk, instanceId) {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s to attach to %s", storageId, instanceId))
		}
		return nil
	})
	if err != nil {
		return err
	}

	return resourceTencentCloudOcloudCbsStorageAttachmentRead(d, meta)
}

func resourceTencentCloudOcloudCbsStorageAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage_attachment.read")()
	defer inconsistentCheck(d, meta)()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment"); err != nil {
		return err
	}

	parts := strings.SplitN(d.Id(), FILED_SP, 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid ocloud CBS attachment id %q, expected <storage_id>#<instance_id>", d.Id())
	}
	storageId, instanceId := parts[0], parts[1]

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	var disk *ocloudcbs.Disk
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeDiskById(ctx, storageId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		disk = res
		return nil
	})
	if err != nil {
		return err
	}
	if !ocloudDiskAttachedToInstance(disk, instanceId) {
		d.SetId("")
		return nil
	}

	_ = d.Set("storage_id", storageId)
	_ = d.Set("instance_id", instanceId)
	if disk.InstanceType != nil && *disk.InstanceType != "" {
		_ = d.Set("instance_type", *disk.InstanceType)
	}
	if disk.DeleteWithInstance != nil {
		_ = d.Set("delete_with_instance", *disk.DeleteWithInstance == 1)
	}
	return nil
}

func resourceTencentCloudOcloudCbsStorageAttachmentUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage_attachment.update")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment"); err != nil {
		return err
	}
	// force_detach is a client-side delete option.
	return resourceTencentCloudOcloudCbsStorageAttachmentRead(d, meta)
}

func resourceTencentCloudOcloudCbsStorageAttachmentDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage_attachment.delete")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment"); err != nil {
		return err
	}

	parts := strings.SplitN(d.Id(), FILED_SP, 2)
	if len(parts) != 2 || parts[0] == "" {
		return fmt.Errorf("invalid ocloud CBS attachment id %q", d.Id())
	}
	storageId := parts[0]
	forceDetach := d.Get("force_detach").(bool)

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	// Pre-check idempotency: if disk is already deleted or detached, nothing to do.
	var alreadyDetached bool
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		disk, e := service.DescribeDiskById(ctx, storageId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		if disk == nil || disk.Attached == nil || !*disk.Attached {
			alreadyDetached = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	if alreadyDetached {
		return nil
	}

	err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.DetachDisk(ctx, storageId, forceDetach); e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		return nil
	})
	if err != nil {
		return err
	}

	lastDetachAt := time.Now()
	sawDetaching := false
	reissueCount := 0
	const maxReissues = 3

	err = resource.Retry(8*time.Minute, func() *resource.RetryError {
		disk, e := service.DescribeDiskById(ctx, storageId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
		}
		if disk == nil || disk.Attached == nil || !*disk.Attached {
			return nil
		}
		state := ""
		if disk.DiskState != nil {
			state = strings.ToUpper(strings.TrimSpace(*disk.DiskState))
		}
		if state == "DETACHING" {
			sawDetaching = true
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s to detach (state=%s)", storageId, state))
		}
		if state == "ATTACHED" && (sawDetaching || time.Since(lastDetachAt) >= 15*time.Second) {
			if reissueCount < maxReissues {
				reissueCount++
				log.Printf("[WARN]%s ocloud CBS disk %s reverted to ATTACHED during detach; re-issuing DetachDisks (attempt %d/%d)\n", logId, storageId, reissueCount, maxReissues)
				if e := service.DetachDisk(ctx, storageId, forceDetach); e != nil {
					return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_attachment", e))
				}
				sawDetaching = false
				lastDetachAt = time.Now()
				time.Sleep(5 * time.Second)
				return resource.RetryableError(fmt.Errorf("re-issued detach for ocloud CBS disk %s (attempt %d)", storageId, reissueCount))
			}
			return resource.NonRetryableError(fmt.Errorf("ocloud CBS disk %s remained ATTACHED after %d detach attempts; ensure the guest OS supports PCI hot-unplug or stop the instance before detaching", storageId, reissueCount+1))
		}
		time.Sleep(3 * time.Second)
		return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s to detach (state=%s)", storageId, state))
	})
	return err
}
