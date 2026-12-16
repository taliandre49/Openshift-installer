package clusterapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	capibm "sigs.k8s.io/cluster-api-provider-ibmcloud/api/powervs/v1beta3"
)

func TestRouteModeLoadBalancerIP(t *testing.T) {
	spec := []capibm.LoadBalancerSource{
		{Provision: capibm.LoadBalancerProvision{Name: "infra-loadbalancer"}},
		{Provision: capibm.LoadBalancerProvision{Name: "infra-loadbalancer-egress", RouteMode: capibm.PowerVSLoadBalancerRouteModeEnabled}},
	}

	for _, tc := range []struct {
		name   string
		spec   []capibm.LoadBalancerSource
		status []capibm.LoadBalancerStatus
		want   string
	}{
		{
			name: "route-mode LB IP is chosen over the public LB",
			spec: spec,
			status: []capibm.LoadBalancerStatus{
				{Name: "infra-loadbalancer", PrivateIPs: []string{"10.245.64.4"}},
				{Name: "infra-loadbalancer-egress", PrivateIPs: []string{"10.245.0.5", "10.245.0.6"}},
			},
			want: "10.245.0.5",
		},
		{
			name:   "route-mode LB has no IP yet",
			spec:   spec,
			status: []capibm.LoadBalancerStatus{{Name: "infra-loadbalancer", PrivateIPs: []string{"10.245.64.4"}}, {Name: "infra-loadbalancer-egress"}},
			want:   "",
		},
		{
			name:   "no route-mode LB declared",
			spec:   spec[:1],
			status: []capibm.LoadBalancerStatus{{Name: "infra-loadbalancer", PrivateIPs: []string{"10.245.64.4"}}},
			want:   "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cluster := &capibm.IBMPowerVSCluster{}
			cluster.Spec.LoadBalancers = tc.spec
			cluster.Status.LoadBalancers = tc.status
			assert.Equal(t, tc.want, routeModeLoadBalancerIP(cluster))
		})
	}
}

func TestDelegateRouteName(t *testing.T) {
	assert.Equal(t, "infra-rt-delegate-10-242-0-0-26", delegateRouteName("infra", "10.242.0.0/26"))
}

func TestSummarizeCIDRs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cidrs   []string
		want    string
		wantErr bool
	}{
		{name: "single subnet is unchanged", cidrs: []string{"10.242.0.0/24"}, want: "10.242.0.0/24"},
		{name: "adjacent subnets", cidrs: []string{"10.242.0.0/25", "10.242.0.128/25"}, want: "10.242.0.0/24"},
		{name: "three zone subnets", cidrs: []string{"10.242.0.0/24", "10.242.64.0/24", "10.242.128.0/24"}, want: "10.242.0.0/16"},
		{name: "order does not matter", cidrs: []string{"10.242.128.0/24", "10.242.0.0/24", "10.242.64.0/24"}, want: "10.242.0.0/16"},
		{name: "unaligned subnets", cidrs: []string{"10.242.64.0/26", "10.242.64.128/26"}, want: "10.242.64.0/24"},
		{name: "distant subnets widen the summary", cidrs: []string{"10.0.0.0/24", "10.200.0.0/24"}, want: "10.0.0.0/8"},
		{name: "unrelated subnets summarize to /0", cidrs: []string{"10.0.0.0/24", "192.168.0.0/24"}, want: "0.0.0.0/0"},
		{name: "invalid CIDR", cidrs: []string{"not-a-cidr"}, wantErr: true},
		{name: "IPv6 CIDR", cidrs: []string{"fd00::/64"}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := summarizeCIDRs(tc.cidrs)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got.String())
		})
	}
}
