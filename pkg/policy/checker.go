package policy

import (
	"context"
	"fmt"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Checker defines the interface for policy enforcement
type Checker interface {
	// CheckCreateVolume validates if a volume creation is allowed
	CheckCreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) error

	// CheckDeleteVolume validates if a volume deletion is allowed
	CheckDeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) error

	// CheckControllerPublishVolume validates if a volume attachment is allowed
	CheckControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) error

	// CheckNodePublishVolume validates if a volume mount is allowed
	CheckNodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) error
}

// NoOpChecker allows all operations (for this PoC)
type NoOpChecker struct{}

func NewNoOpChecker() *NoOpChecker {
	return &NoOpChecker{}
}

func (n *NoOpChecker) CheckCreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) error {
	// Future: Check quota, permissions, etc.
	// For now, allow everything
	return nil
}

func (n *NoOpChecker) CheckDeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) error {
	// Future: Check if user has delete permissions
	return nil
}

func (n *NoOpChecker) CheckControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) error {
	// Future: Check if node/tenant is allowed to attach this volume
	return nil
}

func (n *NoOpChecker) CheckNodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) error {
	// Future: Check mount permissions
	return nil
}

// Example of how to reject a request (for future use):
func ExampleRejectRequest() error {
	// Return gRPC error with appropriate code
	return status.Error(codes.PermissionDenied, "tenant quota exceeded")
}

// Helper to check if an error is a policy rejection
func IsPolicyRejection(err error) bool {
	if err == nil {
		return false
	}
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	return st.Code() == codes.PermissionDenied || st.Code() == codes.ResourceExhausted
}

// Example policy checker that rejects based on volume size
type QuotaChecker struct {
	MaxVolumeSize int64 // in bytes
}

func NewQuotaChecker(maxSize int64) *QuotaChecker {
	return &QuotaChecker{MaxVolumeSize: maxSize}
}

func (q *QuotaChecker) CheckCreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) error {
	if req.CapacityRange != nil && req.CapacityRange.RequiredBytes > q.MaxVolumeSize {
		return status.Errorf(codes.ResourceExhausted,
			"requested volume size %d exceeds quota limit %d",
			req.CapacityRange.RequiredBytes, q.MaxVolumeSize)
	}
	return nil
}

func (q *QuotaChecker) CheckDeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) error {
	return nil
}

func (q *QuotaChecker) CheckControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) error {
	return nil
}

func (q *QuotaChecker) CheckNodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) error {
	return nil
}

// PolicyError wraps a rejection with additional context
type PolicyError struct {
	Code    codes.Code
	Message string
	Details map[string]string
}

func (e *PolicyError) Error() string {
	return fmt.Sprintf("policy violation [%s]: %s", e.Code, e.Message)
}

func (e *PolicyError) GRPCStatus() *status.Status {
	return status.New(e.Code, e.Message)
}
