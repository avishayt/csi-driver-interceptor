package proxy

import (
	"context"
	"fmt"
	"time"

	"csi-driver-interceptor/pkg/logger"
	"csi-driver-interceptor/pkg/policy"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

type NodeProxy struct {
	client csi.NodeClient
	logger *logger.Client
	policy policy.Checker
}

func NewNodeProxy(client csi.NodeClient, log *logger.Client, pol policy.Checker) *NodeProxy {
	return &NodeProxy{
		client: client,
		logger: log,
		policy: pol,
	}
}

func (p *NodeProxy) NodeStageVolume(ctx context.Context, req *csi.NodeStageVolumeRequest) (*csi.NodeStageVolumeResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":          req.GetVolumeId(),
		"staging_target_path": req.GetStagingTargetPath(),
	}
	p.logger.LogRequest("NodeStageVolume", params)
	resp, err := p.client.NodeStageVolume(ctx, req)
	p.logger.LogResponse("NodeStageVolume", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeUnstageVolume(ctx context.Context, req *csi.NodeUnstageVolumeRequest) (*csi.NodeUnstageVolumeResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":          req.GetVolumeId(),
		"staging_target_path": req.GetStagingTargetPath(),
	}
	p.logger.LogRequest("NodeUnstageVolume", params)
	resp, err := p.client.NodeUnstageVolume(ctx, req)
	p.logger.LogResponse("NodeUnstageVolume", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":   req.GetVolumeId(),
		"target_path": req.GetTargetPath(),
	}
	p.logger.LogRequest("NodePublishVolume", params)

	if err := p.policy.CheckNodePublishVolume(ctx, req); err != nil {
		p.logger.LogResponse("NodePublishVolume", params, err, time.Since(start))
		return nil, err
	}

	resp, err := p.client.NodePublishVolume(ctx, req)
	p.logger.LogResponse("NodePublishVolume", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeUnpublishVolume(ctx context.Context, req *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":   req.GetVolumeId(),
		"target_path": req.GetTargetPath(),
	}
	p.logger.LogRequest("NodeUnpublishVolume", params)
	resp, err := p.client.NodeUnpublishVolume(ctx, req)
	p.logger.LogResponse("NodeUnpublishVolume", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeGetVolumeStats(ctx context.Context, req *csi.NodeGetVolumeStatsRequest) (*csi.NodeGetVolumeStatsResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":   req.GetVolumeId(),
		"volume_path": req.GetVolumePath(),
	}
	p.logger.LogRequest("NodeGetVolumeStats", params)
	resp, err := p.client.NodeGetVolumeStats(ctx, req)
	p.logger.LogResponse("NodeGetVolumeStats", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeExpandVolume(ctx context.Context, req *csi.NodeExpandVolumeRequest) (*csi.NodeExpandVolumeResponse, error) {
	start := time.Now()
	params := map[string]string{
		"volume_id":   req.GetVolumeId(),
		"volume_path": req.GetVolumePath(),
		"capacity":    fmt.Sprintf("%d", req.GetCapacityRange().GetRequiredBytes()),
	}
	p.logger.LogRequest("NodeExpandVolume", params)
	resp, err := p.client.NodeExpandVolume(ctx, req)
	p.logger.LogResponse("NodeExpandVolume", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeGetCapabilities(ctx context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	start := time.Now()
	params := map[string]string{}
	p.logger.LogRequest("NodeGetCapabilities", params)
	resp, err := p.client.NodeGetCapabilities(ctx, req)
	p.logger.LogResponse("NodeGetCapabilities", params, err, time.Since(start))
	return resp, err
}

func (p *NodeProxy) NodeGetInfo(ctx context.Context, req *csi.NodeGetInfoRequest) (*csi.NodeGetInfoResponse, error) {
	start := time.Now()
	params := map[string]string{}
	p.logger.LogRequest("NodeGetInfo", params)
	resp, err := p.client.NodeGetInfo(ctx, req)
	if resp != nil {
		params["node_id"] = resp.GetNodeId()
	}
	p.logger.LogResponse("NodeGetInfo", params, err, time.Since(start))
	return resp, err
}
