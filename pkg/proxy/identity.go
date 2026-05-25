package proxy

import (
	"context"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

// IdentityProxy is a simple pass-through for Identity service
type IdentityProxy struct {
	client csi.IdentityClient
}

func NewIdentityProxy(client csi.IdentityClient) *IdentityProxy {
	return &IdentityProxy{client: client}
}

func (p *IdentityProxy) GetPluginInfo(ctx context.Context, req *csi.GetPluginInfoRequest) (*csi.GetPluginInfoResponse, error) {
	return p.client.GetPluginInfo(ctx, req)
}

func (p *IdentityProxy) GetPluginCapabilities(ctx context.Context, req *csi.GetPluginCapabilitiesRequest) (*csi.GetPluginCapabilitiesResponse, error) {
	return p.client.GetPluginCapabilities(ctx, req)
}

func (p *IdentityProxy) Probe(ctx context.Context, req *csi.ProbeRequest) (*csi.ProbeResponse, error) {
	return p.client.Probe(ctx, req)
}
