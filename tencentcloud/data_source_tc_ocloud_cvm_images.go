package tencentcloud

import (
	"context"

	ocloudopcvm "terraform-provider-tencentcloudenterprise/sdk/ocloud/opcvm/v20190625"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCvmImages() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud (underlay) CVM images via OPCVM v2019-06-25.",
		Read:        dataSourceTencentCloudOcloudCvmImagesRead,

		Schema: map[string]*schema.Schema{
			"image_uuid": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Exact image UUID filter.",
			},
			"image_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Short image ID filter (e.g. `img-xxxx`).",
			},
			"image_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Image type filter: `PUBLIC_IMAGE` or `PRIVATE_IMAGE`.",
			},
			"resource_type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Resource type filter (e.g. `O_CLOUD_RESOURCE`, `T_CLOUD_RESOURCE`).",
			},
			"os_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Case-insensitive substring match against `os_name`.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"image_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching images.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"image_uuid": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Global image UUID.",
						},
						"image_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Short image ID.",
						},
						"image_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Image name.",
						},
						"os_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Operating system name.",
						},
						"os_key": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Operating system key.",
						},
						"platform": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "OS platform.",
						},
						"architecture": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "CPU architecture.",
						},
						"image_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Image type.",
						},
						"image_state": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Image state.",
						},
						"resource_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Resource type (`O_CLOUD_RESOURCE` or `T_CLOUD_RESOURCE`).",
						},
						"image_size": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Image capacity size in GB.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCvmImagesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cvm_images.read")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_images"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	var images []*ocloudopcvm.Image
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeImagesByFilter(
			ctx,
			d.Get("image_uuid").(string),
			d.Get("image_id").(string),
			d.Get("image_type").(string),
			d.Get("resource_type").(string),
			d.Get("os_name").(string),
		)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_images", e))
		}
		images = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(images))
	list := make([]map[string]interface{}, 0, len(images))
	for _, img := range images {
		if img == nil {
			continue
		}
		item := map[string]interface{}{}
		if img.ImageUuid != nil {
			item["image_uuid"] = *img.ImageUuid
			ids = append(ids, *img.ImageUuid)
		}
		if img.ImageId != nil {
			item["image_id"] = *img.ImageId
		}
		if img.ImageName != nil {
			item["image_name"] = *img.ImageName
		}
		if img.OsName != nil {
			item["os_name"] = *img.OsName
		}
		if img.OsKey != nil {
			item["os_key"] = *img.OsKey
		}
		if img.Platform != nil {
			item["platform"] = *img.Platform
		}
		if img.Architecture != nil {
			item["architecture"] = *img.Architecture
		}
		if img.ImageType != nil {
			item["image_type"] = *img.ImageType
		}
		if img.ImageState != nil {
			item["image_state"] = *img.ImageState
		}
		if img.ResourceType != nil {
			item["resource_type"] = *img.ResourceType
		}
		if img.ImgCapacitySize != nil {
			item["image_size"] = int(*img.ImgCapacitySize)
		} else if img.ImageSize != nil {
			item["image_size"] = int(*img.ImageSize)
		}
		list = append(list, item)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("image_list", list); err != nil {
		return err
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
