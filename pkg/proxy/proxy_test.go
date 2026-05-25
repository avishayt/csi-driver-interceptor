package proxy

import (
	"context"
	"net"
	"testing"
	"time"

	"csi-driver-interceptor/pkg/logger"
	"csi-driver-interceptor/pkg/policy"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Mock CSI driver
type mockDriver struct {
	csi.UnimplementedControllerServer
	csi.UnimplementedNodeServer
	createVolumeCalled bool
}

func (m *mockDriver) CreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) (*csi.CreateVolumeResponse, error) {
	m.createVolumeCalled = true
	return &csi.CreateVolumeResponse{
		Volume: &csi.Volume{
			VolumeId:      "vol-test-123",
			CapacityBytes: 1073741824,
		},
	}, nil
}

func (m *mockDriver) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	return &csi.NodePublishVolumeResponse{}, nil
}

func TestProxyForwardsCreateVolume(t *testing.T) {
	// Start mock driver
	driverSocket := "/tmp/test-driver.sock"
	listener, _ := net.Listen("unix", driverSocket)
	defer listener.Close()

	driver := &mockDriver{}
	driverServer := grpc.NewServer()
	csi.RegisterControllerServer(driverServer, driver)
	go driverServer.Serve(listener)
	defer driverServer.Stop()

	time.Sleep(100 * time.Millisecond)

	// Connect proxy to driver
	conn, err := grpc.Dial("unix://"+driverSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect to driver: %v", err)
	}
	defer conn.Close()

	// Create proxy
	log := logger.NewClient("http://localhost:9999") // Won't actually send
	pol := policy.NewNoOpChecker()
	proxy := NewControllerProxy(csi.NewControllerClient(conn), log, pol)

	// Test CreateVolume through proxy
	req := &csi.CreateVolumeRequest{
		Name: "test-volume",
		CapacityRange: &csi.CapacityRange{
			RequiredBytes: 1073741824,
		},
		VolumeCapabilities: []*csi.VolumeCapability{
			{
				AccessMode: &csi.VolumeCapability_AccessMode{
					Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
				},
			},
		},
	}

	resp, err := proxy.CreateVolume(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateVolume failed: %v", err)
	}

	if !driver.createVolumeCalled {
		t.Error("Driver CreateVolume was not called")
	}

	if resp.Volume.VolumeId != "vol-test-123" {
		t.Errorf("Expected volume ID 'vol-test-123', got '%s'", resp.Volume.VolumeId)
	}
}

func TestPolicyRejectsCreateVolume(t *testing.T) {
	driverSocket := "/tmp/test-driver-policy.sock"
	listener, _ := net.Listen("unix", driverSocket)
	defer listener.Close()

	driver := &mockDriver{}
	driverServer := grpc.NewServer()
	csi.RegisterControllerServer(driverServer, driver)
	go driverServer.Serve(listener)
	defer driverServer.Stop()

	time.Sleep(100 * time.Millisecond)

	conn, _ := grpc.Dial("unix://"+driverSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()

	log := logger.NewClient("http://localhost:9999")
	pol := policy.NewQuotaChecker(1024 * 1024) // 1MB quota
	proxy := NewControllerProxy(csi.NewControllerClient(conn), log, pol)

	// Request 10MB - should be rejected
	req := &csi.CreateVolumeRequest{
		Name: "test-volume",
		CapacityRange: &csi.CapacityRange{
			RequiredBytes: 10 * 1024 * 1024,
		},
	}

	_, err := proxy.CreateVolume(context.Background(), req)
	if err == nil {
		t.Fatal("Expected error for over-quota volume, got nil")
	}

	if driver.createVolumeCalled {
		t.Error("Driver should not have been called when policy rejects")
	}
	driver.createVolumeCalled = false

	// Request 512KB - should succeed
	req.CapacityRange.RequiredBytes = 512 * 1024
	_, err = proxy.CreateVolume(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected success for under-quota volume, got error: %v", err)
	}

	if !driver.createVolumeCalled {
		t.Error("Driver should have been called when policy allows")
	}
}
