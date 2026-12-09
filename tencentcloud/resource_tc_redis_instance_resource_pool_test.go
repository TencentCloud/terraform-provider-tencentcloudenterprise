package tencentcloud

import (
	"testing"

	redis "terraform-provider-tencentcloudenterprise/sdk/redis/v20180412"
)

func TestRedisResourcePoolOptions(t *testing.T) {
	t.Parallel()

	req := redis.NewCreateInstancesRequest()
	WithResourceName("pool-a")(req)
	WithResourceArch("arm64")(req)

	if req.ResourceName == nil || *req.ResourceName != "pool-a" {
		t.Fatalf("ResourceName = %v, want %q", req.ResourceName, "pool-a")
	}
	if req.ResourceArch == nil || *req.ResourceArch != "arm64" {
		t.Fatalf("ResourceArch = %v, want %q", req.ResourceArch, "arm64")
	}
}

func TestRedisResourcePoolSchema(t *testing.T) {
	t.Parallel()

	s := resourceTencentCloudRedisInstance().Schema

	poolID, ok := s["resource_pool_id"]
	if !ok {
		t.Fatal("resource_pool_id schema missing")
	}
	if poolID.Deprecated != "" {
		t.Fatalf("resource_pool_id.Deprecated = %q, want empty", poolID.Deprecated)
	}
	if len(poolID.ConflictsWith) != 2 || poolID.ConflictsWith[0] != "resource_name" || poolID.ConflictsWith[1] != "resource_arch" {
		t.Fatalf("resource_pool_id.ConflictsWith = %v, want [resource_name resource_arch]", poolID.ConflictsWith)
	}

	for _, tc := range []struct {
		field        string
		requiredWith string
	}{
		{field: "resource_name", requiredWith: "resource_arch"},
		{field: "resource_arch", requiredWith: "resource_name"},
	} {
		f, ok := s[tc.field]
		if !ok {
			t.Fatalf("%s schema missing", tc.field)
		}
		if !f.ForceNew {
			t.Fatalf("%s.ForceNew = false, want true", tc.field)
		}
		if len(f.RequiredWith) != 1 || f.RequiredWith[0] != tc.requiredWith {
			t.Fatalf("%s.RequiredWith = %v, want [%s]", tc.field, f.RequiredWith, tc.requiredWith)
		}
		if len(f.ConflictsWith) != 1 || f.ConflictsWith[0] != "resource_pool_id" {
			t.Fatalf("%s.ConflictsWith = %v, want [resource_pool_id]", tc.field, f.ConflictsWith)
		}
		if f.ValidateFunc == nil {
			t.Fatalf("%s.ValidateFunc is nil", tc.field)
		}
		for _, invalid := range []string{"", "   "} {
			if _, errs := f.ValidateFunc(invalid, tc.field); len(errs) == 0 {
				t.Fatalf("%s.ValidateFunc(%q) returned no errors, want error", tc.field, invalid)
			}
		}
		if _, errs := f.ValidateFunc("pool-a", tc.field); len(errs) != 0 {
			t.Fatalf("%s.ValidateFunc(%q) returned errors: %v", tc.field, "pool-a", errs)
		}
	}
}
