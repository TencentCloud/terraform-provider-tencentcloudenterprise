package tencentcloud

import (
	"math"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func TestValidateNodePoolCapacityWait(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		wait         bool
		autoScale    bool
		hasTolerance bool
		wantErr      bool
	}{
		{name: "wait disabled without scale_tolerance", wait: false, autoScale: true, hasTolerance: false, wantErr: false},
		{name: "wait enabled with autoScale disabled", wait: true, autoScale: false, hasTolerance: false, wantErr: false},
		{name: "wait enabled with scale_tolerance", wait: true, autoScale: false, hasTolerance: true, wantErr: false},
		{name: "wait enabled with autoScale enabled", wait: true, autoScale: true, hasTolerance: false, wantErr: true},
		{name: "scale_tolerance without wait", wait: false, autoScale: false, hasTolerance: true, wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateNodePoolCapacityWait(tt.wait, tt.autoScale, tt.hasTolerance)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateNodePoolCapacityWait(%v, %v, %v) error = %v, wantErr %v",
					tt.wait, tt.autoScale, tt.hasTolerance, err, tt.wantErr)
			}
		})
	}
}

func TestNodePoolCapacityConverged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		target    int64
		total     int64
		normal    int64
		tolerance int
		want      bool
	}{
		{name: "zero target converged", target: 0, total: 0, normal: 0, tolerance: 100, want: true},
		{name: "zero target with excess total", target: 0, total: 1, normal: 0, tolerance: 100, want: false},
		{name: "100 percent exact", target: 4, total: 4, normal: 4, tolerance: 100, want: true},
		{name: "100 percent missing normal", target: 4, total: 4, normal: 3, tolerance: 100, want: false},
		{name: "80 percent of 5 requires 4", target: 5, total: 5, normal: 4, tolerance: 80, want: true},
		{name: "80 percent of 5 rejects 3", target: 5, total: 5, normal: 3, tolerance: 80, want: false},
		{name: "80 percent of 3 rounds up to 3", target: 3, total: 3, normal: 2, tolerance: 80, want: false},
		{name: "80 percent of 3 passes with 3", target: 3, total: 3, normal: 3, tolerance: 80, want: true},
		{name: "0 percent permits zero normal when total <= target", target: 3, total: 2, normal: 0, tolerance: 0, want: true},
		{name: "excess total blocks even at 0 percent", target: 3, total: 4, normal: 3, tolerance: 0, want: false},
		{name: "normal greater than total invalid", target: 3, total: 2, normal: 3, tolerance: 50, want: false},
		{name: "negative target invalid", target: -1, total: 0, normal: 0, tolerance: 100, want: false},
		{name: "out of range tolerance invalid", target: 3, total: 3, normal: 3, tolerance: 101, want: false},
		{name: "large target avoids int64 overflow", target: math.MaxInt64, total: math.MaxInt64, normal: math.MaxInt64, tolerance: 100, want: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := nodePoolCapacityConverged(tt.target, tt.total, tt.normal, tt.tolerance)
			if got != tt.want {
				t.Fatalf("nodePoolCapacityConverged(%d, %d, %d, %d) = %v, want %v",
					tt.target, tt.total, tt.normal, tt.tolerance, got, tt.want)
			}
		})
	}
}

func TestNodePoolToleranceConfigured(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		config   cty.Value
		fallback bool
		want     bool
	}{
		{
			name: "explicit zero",
			config: cty.ObjectVal(map[string]cty.Value{
				"scale_tolerance": cty.NumberIntVal(0),
			}),
			fallback: false,
			want:     true,
		},
		{
			name: "explicit 80",
			config: cty.ObjectVal(map[string]cty.Value{
				"scale_tolerance": cty.NumberIntVal(80),
			}),
			fallback: false,
			want:     true,
		},
		{
			name: "null attribute ignores true fallback",
			config: cty.ObjectVal(map[string]cty.Value{
				"scale_tolerance": cty.NullVal(cty.Number),
			}),
			fallback: true,
			want:     false,
		},
		{
			name: "unknown attribute counts as configured",
			config: cty.ObjectVal(map[string]cty.Value{
				"scale_tolerance": cty.UnknownVal(cty.Number),
			}),
			fallback: false,
			want:     true,
		},
		{
			name:     "nil config uses fallback true",
			config:   cty.NilVal,
			fallback: true,
			want:     true,
		},
		{
			name:     "unknown config uses fallback false",
			config:   cty.UnknownVal(cty.DynamicPseudoType),
			fallback: false,
			want:     false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := nodePoolToleranceConfigured(tt.config, tt.fallback)
			if got != tt.want {
				t.Fatalf("nodePoolToleranceConfigured() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNodePoolCapacityTerminalLifeState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		lifeState *string
		wantState string
		wantTerm  bool
	}{
		{name: "nil life state", lifeState: nil, wantState: "", wantTerm: false},
		{name: "normal", lifeState: helper.String("normal"), wantState: "", wantTerm: false},
		{name: "creating", lifeState: helper.String("creating"), wantState: "", wantTerm: false},
		{name: "updating", lifeState: helper.String("updating"), wantState: "", wantTerm: false},
		{name: "abnormal", lifeState: helper.String("abnormal"), wantState: "abnormal", wantTerm: true},
		{name: "deleting", lifeState: helper.String("deleting"), wantState: "deleting", wantTerm: true},
		{name: "deleted", lifeState: helper.String("deleted"), wantState: "deleted", wantTerm: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotState, gotTerm := nodePoolCapacityTerminalLifeState(tt.lifeState)
			if gotState != tt.wantState || gotTerm != tt.wantTerm {
				t.Fatalf("nodePoolCapacityTerminalLifeState() = (%q, %v), want (%q, %v)",
					gotState, gotTerm, tt.wantState, tt.wantTerm)
			}
		})
	}
}

func TestNodePoolCapacityWaitSchema(t *testing.T) {
	t.Parallel()

	s := resourceTencentCloudKubernetesNodePool().Schema
	if _, ok := s["wait_node_ready"]; !ok {
		t.Fatal("wait_node_ready missing from schema")
	}
	if _, ok := s["scale_tolerance"]; !ok {
		t.Fatal("scale_tolerance missing from schema")
	}
}
