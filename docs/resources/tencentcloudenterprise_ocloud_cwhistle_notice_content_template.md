---
subcategory: "Ocloud - CWhistle (Monitoring & Alerting)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cwhistle_notice_content_template"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cwhistle_notice_content_template"
description: |-
  Provides a resource to create and manage an OSP CWhistle (infrastore) notification content template (`NoticeContentTmpl`).
---

# tencentcloudenterprise_ocloud_cwhistle_notice_content_template

Provides a resource to create and manage an OSP CWhistle (infrastore) notification content template (`NoticeContentTmpl`).

## Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_notice_content_template" "example" {
  name            = "tf-example-notice-tmpl"
  matching_source = "MT_PROME"

  notice_contents {
    matching_channel = "email"

    content_templates {
      matching_status = "firing"
      title           = base64encode("[Alarm] {{ .AlertObject }}")
      content         = base64encode("Firing: {{ .AlertObject }}")
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) Notification content template name.
* `notice_contents` - (Required, List) Per-channel notification content templates.
* `matching_source` - (Optional, String) Alarm source identifier (e.g. `MT_PROME`).

The `content_templates` object supports the following:

* `matching_status` - (Required, String) Alarm status (`firing` or `resolved`).
* `content` - (Optional, String) Base64-encoded notification body template.
* `req_body` - (Optional, String) Base64-encoded HTTP request body template for callback channel.
* `req_headers` - (Optional, List) HTTP headers for callback channel.
* `title` - (Optional, String) Base64-encoded notification title template.

The `notice_contents` object supports the following:

* `content_templates` - (Required, List) Templates by alarm status.
* `matching_channel` - (Required, String) Channel name (`email`, `sms`, `wecom`, `voice`, `callback`).

The `req_headers` object supports the following:

* `name` - (Required, String) Header key.
* `value` - (Required, String) Header value.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `created_at` - Creation timestamp.
* `template_source` - Template source: `1` (system preset) or `2` (custom).
* `updated_at` - Last update timestamp.
* `updated_by` - Last updater username.

## Import

tencentcloudenterprise_ocloud_cwhistle_notice_content_template can be imported using the id, e.g.

```
Infrastore notice content template can be imported using its string id (e.g. `ntpl-xxxxxxxx`), e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_notice_content_template.example ntpl-xxxxxxxx
```
```

