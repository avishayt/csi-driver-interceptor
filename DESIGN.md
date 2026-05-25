# CSI Driver Interceptor - Design Document

## Summary

This PoC intercepts CSI driver gRPC calls by inserting a proxy between sidecar containers and the real CSI driver. Unlike the admission webhook approach (csi-interceptor-poc), this operates at the driver layer with full visibility into CSI operations.

## Architecture Comparison

### Webhook Interceptor (Previous PoC)
- **Layer**: Kubernetes API
- **Visibility**: PVC/VolumeAttachment/VolumeSnapshot objects
- **Events**: 8 lifecycle events (create/attach/provision/snapshot)
- **Rejection**: Block at API level before CSI call

### gRPC Proxy (This PoC)
- **Layer**: CSI driver gRPC interface
- **Visibility**: ALL CSI RPC calls with full parameters
- **Events**: 20+ CSI methods (CreateVolume, NodePublishVolume, etc.)
- **Rejection**: Block at driver level with gRPC error codes

## Key Components

**proxy/controller.go** - Intercepts Controller service (CreateVolume, DeleteVolume, ControllerPublishVolume, etc.)
**proxy/node.go** - Intercepts Node service (NodePublishVolume, NodeStageVolume, NodeExpandVolume, etc.)
**proxy/identity.go** - Pass-through for Identity service
**policy/checker.go** - Policy enforcement framework (NoOp, Quota, future: OSAC integration)
**logger/client.go** - HTTP logging to external service

## Deployment Pattern

```yaml
# Sidecars → /csi/csi.sock (PROXY)
# Proxy → /driver/csi.sock (REAL DRIVER)

volumes:
- name: socket-dir       # /csi - sidecars + proxy
- name: driver-socket    # /driver - proxy + real driver
```

## Policy Framework

**Current**: `NoOpChecker` - allows everything
**Example**: `QuotaChecker` - rejects volumes > size limit
**Future**: OSAC control plane integration for tenant quotas, permissions, etc.

## Use Cases

1. **Audit**: Log all CSI operations with parameters
2. **Policy**: Enforce quotas, tenant isolation at driver level
3. **Testing**: Inject failures for chaos engineering
4. **Monitoring**: Track CSI RPC latencies

## Trade-offs vs Webhook

**Advantages:**
- Full CSI operation visibility
- Can see actual volume IDs, node IDs, mount options
- Works regardless of Kubernetes version

**Disadvantages:**
- Requires modifying driver deployment
- Adds latency to every CSI RPC
- More complex (must implement all CSI methods)
- Driver-specific deployment

## Next Steps

1. Deploy alongside hostpath CSI driver in kind
2. Test with real volume operations
3. Add OSAC control plane policy integration
4. Add metrics and observability
