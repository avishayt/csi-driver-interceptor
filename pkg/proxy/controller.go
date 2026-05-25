package proxy

import (
	"context"
	"fmt"
	"time"

	"csi-driver-interceptor/pkg/logger"
	"csi-driver-interceptor/pkg/policy"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

// ControllerProxy implements csi.ControllerServer and forwards to the real driver
type ControllerProxy struct {
	client csi.ControllerClient
	logger *logger.Client
	policy policy.Checker
}

func NewControllerProxy(client csi.ControllerClient, log *logger.Client, pol policy.Checker) *ControllerProxy {
	return &ControllerProxy{
		client: client,
		logger: log,
		policy: pol,
	}
}

func (p *ControllerProxy) CreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) (*csi.CreateVolumeResponse, error) {
	start := time.Now()

	// Log request
	params := map[string]string{
		"name":     req.GetName(),
		"capacity": fmt.Sprintf("%d", req.GetCapacityRange().GetRequiredBytes()),
	}
	if len(req.GetVolumeCapabilities()) > 0 {
		params["access_mode"] = req.GetVolumeCapabilities()[0].GetAccessMode().GetMode().String()
	}
	p.logger.LogRequest("CreateVolume", params)

	// Check policy
	if err := p.policy.CheckCreateVolume(ctx, req); err != nil {
		p.logger.LogResponse("CreateVolume", params, err, time.Since(start))
		return nil, err
	}

	// Forward to real driver
	resp, err := p.client.CreateVolume(ctx, req)

	// Log response
	if resp != nil && resp.Volume != nil {
		params["volume_id"] = resp.Volume.VolumeId
	}
	p.logger.LogResponse("CreateVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) DeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) (*csi.DeleteVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
	}
	p.logger.LogRequest("DeleteVolume", params)

	if err := p.policy.CheckDeleteVolume(ctx, req); err != nil {
		p.logger.LogResponse("DeleteVolume", params, err, time.Since(start))
		return nil, err
	}

	resp, err := p.client.DeleteVolume(ctx, req)
	p.logger.LogResponse("DeleteVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) (*csi.ControllerPublishVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
		"node_id":   req.GetNodeId(),
	}
	p.logger.LogRequest("ControllerPublishVolume", params)

	if err := p.policy.CheckControllerPublishVolume(ctx, req); err != nil {
		p.logger.LogResponse("ControllerPublishVolume", params, err, time.Since(start))
		return nil, err
	}

	resp, err := p.client.ControllerPublishVolume(ctx, req)
	p.logger.LogResponse("ControllerPublishVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerUnpublishVolume(ctx context.Context, req *csi.ControllerUnpublishVolumeRequest) (*csi.ControllerUnpublishVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
		"node_id":   req.GetNodeId(),
	}
	p.logger.LogRequest("ControllerUnpublishVolume", params)

	resp, err := p.client.ControllerUnpublishVolume(ctx, req)
	p.logger.LogResponse("ControllerUnpublishVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ValidateVolumeCapabilities(ctx context.Context, req *csi.ValidateVolumeCapabilitiesRequest) (*csi.ValidateVolumeCapabilitiesResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
	}
	p.logger.LogRequest("ValidateVolumeCapabilities", params)

	resp, err := p.client.ValidateVolumeCapabilities(ctx, req)
	p.logger.LogResponse("ValidateVolumeCapabilities", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ListVolumes(ctx context.Context, req *csi.ListVolumesRequest) (*csi.ListVolumesResponse, error) {
	start := time.Now()

	params := map[string]string{
		"max_entries": fmt.Sprintf("%d", req.GetMaxEntries()),
	}
	p.logger.LogRequest("ListVolumes", params)

	resp, err := p.client.ListVolumes(ctx, req)

	if resp != nil {
		params["count"] = fmt.Sprintf("%d", len(resp.Entries))
	}
	p.logger.LogResponse("ListVolumes", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) GetCapacity(ctx context.Context, req *csi.GetCapacityRequest) (*csi.GetCapacityResponse, error) {
	start := time.Now()

	params := map[string]string{}
	p.logger.LogRequest("GetCapacity", params)

	resp, err := p.client.GetCapacity(ctx, req)

	if resp != nil {
		params["available_capacity"] = fmt.Sprintf("%d", resp.AvailableCapacity)
	}
	p.logger.LogResponse("GetCapacity", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerGetCapabilities(ctx context.Context, req *csi.ControllerGetCapabilitiesRequest) (*csi.ControllerGetCapabilitiesResponse, error) {
	start := time.Now()

	params := map[string]string{}
	p.logger.LogRequest("ControllerGetCapabilities", params)

	resp, err := p.client.ControllerGetCapabilities(ctx, req)
	p.logger.LogResponse("ControllerGetCapabilities", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) CreateSnapshot(ctx context.Context, req *csi.CreateSnapshotRequest) (*csi.CreateSnapshotResponse, error) {
	start := time.Now()

	params := map[string]string{
		"name":            req.GetName(),
		"source_volume_id": req.GetSourceVolumeId(),
	}
	p.logger.LogRequest("CreateSnapshot", params)

	resp, err := p.client.CreateSnapshot(ctx, req)

	if resp != nil && resp.Snapshot != nil {
		params["snapshot_id"] = resp.Snapshot.SnapshotId
	}
	p.logger.LogResponse("CreateSnapshot", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) DeleteSnapshot(ctx context.Context, req *csi.DeleteSnapshotRequest) (*csi.DeleteSnapshotResponse, error) {
	start := time.Now()

	params := map[string]string{
		"snapshot_id": req.GetSnapshotId(),
	}
	p.logger.LogRequest("DeleteSnapshot", params)

	resp, err := p.client.DeleteSnapshot(ctx, req)
	p.logger.LogResponse("DeleteSnapshot", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ListSnapshots(ctx context.Context, req *csi.ListSnapshotsRequest) (*csi.ListSnapshotsResponse, error) {
	start := time.Now()

	params := map[string]string{
		"max_entries": fmt.Sprintf("%d", req.GetMaxEntries()),
	}
	p.logger.LogRequest("ListSnapshots", params)

	resp, err := p.client.ListSnapshots(ctx, req)

	if resp != nil {
		params["count"] = fmt.Sprintf("%d", len(resp.Entries))
	}
	p.logger.LogResponse("ListSnapshots", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerExpandVolume(ctx context.Context, req *csi.ControllerExpandVolumeRequest) (*csi.ControllerExpandVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id":    req.GetVolumeId(),
		"new_capacity": fmt.Sprintf("%d", req.GetCapacityRange().GetRequiredBytes()),
	}
	p.logger.LogRequest("ControllerExpandVolume", params)

	resp, err := p.client.ControllerExpandVolume(ctx, req)
	p.logger.LogResponse("ControllerExpandVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerGetVolume(ctx context.Context, req *csi.ControllerGetVolumeRequest) (*csi.ControllerGetVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
	}
	p.logger.LogRequest("ControllerGetVolume", params)

	resp, err := p.client.ControllerGetVolume(ctx, req)
	p.logger.LogResponse("ControllerGetVolume", params, err, time.Since(start))

	return resp, err
}

func (p *ControllerProxy) ControllerModifyVolume(ctx context.Context, req *csi.ControllerModifyVolumeRequest) (*csi.ControllerModifyVolumeResponse, error) {
	start := time.Now()

	params := map[string]string{
		"volume_id": req.GetVolumeId(),
	}
	p.logger.LogRequest("ControllerModifyVolume", params)

	resp, err := p.client.ControllerModifyVolume(ctx, req)
	p.logger.LogResponse("ControllerModifyVolume", params, err, time.Since(start))

	return resp, err
}
