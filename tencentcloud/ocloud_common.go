package tencentcloud

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// isOcloudResourceType reports whether a provider resource or data source name
// belongs to the operations-console (Ocloud / yunapi3) plane.
func isOcloudResourceType(name string) bool {
	return strings.Contains(name, "_ocloud_")
}

// ocloudMeta resolves the operations-console (Ocloud) client from provider meta
// and guards against missing configuration or accidental tenant (api3.*) routing.
// It returns a scoped *TencentCloudClient whose apiV3Conn points to ocloudConn so
// both dedicated Ocloud services and reused CAM CRUD helpers transparently target
// the operations gateway (yunapi3).
func ocloudMeta(meta interface{}, resourceType string) (*TencentCloudClient, error) {
	if meta == nil {
		return nil, fmt.Errorf("provider client is not configured for %q", resourceType)
	}
	client, ok := meta.(*TencentCloudClient)
	if !ok || client == nil {
		return nil, fmt.Errorf("invalid provider client for %q", resourceType)
	}
	conn := client.OcloudConn()
	if conn == nil {
		return nil, fmt.Errorf(
			"resource %q is an operations-console (Ocloud) resource, but no Ocloud credentials/domain are configured; configure the provider `ocloud {}` block (or TENCENTCLOUD_OCLOUD_SECRET_ID / TENCENTCLOUD_OCLOUD_SECRET_KEY / TENCENTCLOUD_OCLOUD_DOMAIN), or set top-level domain to yunapi3.<env>",
			resourceType,
		)
	}
	if err := validateOcloudDomain(strings.TrimSpace(conn.Domain), resourceType); err != nil {
		return nil, err
	}
	return &TencentCloudClient{
		apiV3Conn:  conn,
		ocloudConn: conn,
	}, nil
}

// validateOcloudEndpoint guards operations-console (Ocloud) resources and
// data sources against being invoked without an operations API endpoint or against
// a tenant API endpoint (api3.*).
func validateOcloudEndpoint(meta interface{}, resourceType string) error {
	if meta == nil {
		return nil
	}
	client, ok := meta.(*TencentCloudClient)
	if !ok || client == nil {
		return nil
	}
	conn := client.OcloudConn()
	if conn == nil {
		return fmt.Errorf(
			"resource %q is an operations-console (Ocloud) resource, but no Ocloud credentials/domain are configured",
			resourceType,
		)
	}
	return validateOcloudDomain(strings.TrimSpace(conn.Domain), resourceType)
}

func validateOcloudDomain(domain, resourceType string) error {
	lower := strings.ToLower(strings.TrimSpace(domain))
	if strings.HasPrefix(lower, "api3.") {
		return fmt.Errorf(
			"resource %q is an operations-console (Ocloud) resource and requires the operations API domain (e.g. yunapi3.<env>) with operations credentials; configure the provider `ocloud {}` block (or TENCENTCLOUD_OCLOUD_*) or set domain to yunapi3.<env>, got tenant domain %q",
			resourceType, domain,
		)
	}
	return nil
}

// validateTenantEndpoint guards tenant resources and data sources against being
// invoked when only the Ocloud block is configured or when top-level domain points
// to the operations gateway (yunapi3.*).
func validateTenantEndpoint(meta interface{}, resourceType string) error {
	if meta == nil {
		return nil
	}
	client, ok := meta.(*TencentCloudClient)
	if !ok || client == nil {
		return nil
	}
	if client.apiV3Conn == nil {
		return fmt.Errorf(
			"resource %q is a tenant resource, but no tenant credentials/domain are configured; set top-level secret_id, secret_key, and domain (e.g. api3.<env>) or TENCENTCLOUD_SECRET_ID / TENCENTCLOUD_SECRET_KEY / TENCENTCLOUD_DOMAIN",
			resourceType,
		)
	}
	return validateTenantDomain(strings.TrimSpace(client.apiV3Conn.Domain), resourceType)
}

func validateTenantDomain(domain, resourceType string) error {
	lower := strings.ToLower(strings.TrimSpace(domain))
	if strings.HasPrefix(lower, "yunapi3.") {
		return fmt.Errorf(
			"resource %q is a tenant resource and cannot use operations API domain %q; set top-level domain to the tenant gateway (e.g. api3.<env>) and put operations credentials inside the `ocloud {}` block (or TENCENTCLOUD_OCLOUD_*)",
			resourceType, domain,
		)
	}
	return nil
}

// wrapOcloudApiError enriches InvalidAction / Type 3001 errors returned by
// operations-console resources with actionable endpoint guidance.
func wrapOcloudApiError(meta interface{}, resourceType string, err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "InvalidAction") || strings.Contains(msg, "Type 3001") {
		domain := ""
		if client, ok := meta.(*TencentCloudClient); ok && client != nil {
			if conn := client.OcloudConn(); conn != nil {
				domain = conn.Domain
			}
		}
		return fmt.Errorf(
			"%w (hint: %q is an operations-console resource; verify Ocloud domain %q points to the operations gateway such as yunapi3.<env> and uses operations AK/SK)",
			err, resourceType, domain,
		)
	}
	return err
}

// wrapPlaneGuards attaches automatic dual-plane routing and bidirectional endpoint
// guards to every registered resource and data source in the provider.
//   - *_ocloud_* entries resolve and route transparently to ocloudConn (falling back
//     to apiV3Conn for pure TCE-Lite deployments), rejecting api3.* domains.
//   - All other entries require a tenant apiV3Conn and reject yunapi3.* domains.
func wrapPlaneGuards(p *schema.Provider) {
	if p == nil {
		return
	}
	for name, r := range p.ResourcesMap {
		if r == nil {
			continue
		}
		wrapResourcePlane(name, r, isOcloudResourceType(name))
	}
	for name, ds := range p.DataSourcesMap {
		if ds == nil {
			continue
		}
		wrapResourcePlane(name, ds, isOcloudResourceType(name))
	}
}

func wrapResourcePlane(name string, r *schema.Resource, isOcloud bool) {
	resolveMeta := func(meta interface{}) (interface{}, error) {
		if isOcloud {
			return ocloudMeta(meta, name)
		}
		if err := validateTenantEndpoint(meta, name); err != nil {
			return nil, err
		}
		return meta, nil
	}

	if r.Create != nil {
		orig := r.Create
		r.Create = func(d *schema.ResourceData, meta interface{}) error {
			m, err := resolveMeta(meta)
			if err != nil {
				return err
			}
			err = orig(d, m)
			if isOcloud {
				return wrapOcloudApiError(m, name, err)
			}
			return err
		}
	}
	if r.CreateContext != nil {
		orig := r.CreateContext
		r.CreateContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			m, err := resolveMeta(meta)
			if err != nil {
				return diag.FromErr(err)
			}
			return orig(ctx, d, m)
		}
	}
	if r.Read != nil {
		orig := r.Read
		r.Read = func(d *schema.ResourceData, meta interface{}) error {
			m, err := resolveMeta(meta)
			if err != nil {
				return err
			}
			err = orig(d, m)
			if isOcloud {
				return wrapOcloudApiError(m, name, err)
			}
			return err
		}
	}
	if r.ReadContext != nil {
		orig := r.ReadContext
		r.ReadContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			m, err := resolveMeta(meta)
			if err != nil {
				return diag.FromErr(err)
			}
			return orig(ctx, d, m)
		}
	}
	if r.Update != nil {
		orig := r.Update
		r.Update = func(d *schema.ResourceData, meta interface{}) error {
			m, err := resolveMeta(meta)
			if err != nil {
				return err
			}
			err = orig(d, m)
			if isOcloud {
				return wrapOcloudApiError(m, name, err)
			}
			return err
		}
	}
	if r.UpdateContext != nil {
		orig := r.UpdateContext
		r.UpdateContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			m, err := resolveMeta(meta)
			if err != nil {
				return diag.FromErr(err)
			}
			return orig(ctx, d, m)
		}
	}
	if r.Delete != nil {
		orig := r.Delete
		r.Delete = func(d *schema.ResourceData, meta interface{}) error {
			m, err := resolveMeta(meta)
			if err != nil {
				return err
			}
			err = orig(d, m)
			if isOcloud {
				return wrapOcloudApiError(m, name, err)
			}
			return err
		}
	}
	if r.DeleteContext != nil {
		orig := r.DeleteContext
		r.DeleteContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			m, err := resolveMeta(meta)
			if err != nil {
				return diag.FromErr(err)
			}
			return orig(ctx, d, m)
		}
	}
	if r.Importer != nil {
		if r.Importer.State != nil {
			orig := r.Importer.State
			r.Importer.State = func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				m, err := resolveMeta(meta)
				if err != nil {
					return nil, err
				}
				return orig(d, m)
			}
		}
		if r.Importer.StateContext != nil {
			orig := r.Importer.StateContext
			r.Importer.StateContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				m, err := resolveMeta(meta)
				if err != nil {
					return nil, err
				}
				return orig(ctx, d, m)
			}
		}
	}
}
