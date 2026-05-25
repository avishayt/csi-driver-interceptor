package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"csi-driver-interceptor/pkg/logger"
	"csi-driver-interceptor/pkg/policy"
	"csi-driver-interceptor/pkg/proxy"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	proxySocket := flag.String("proxy-socket", "/csi/csi.sock", "Socket for sidecars to connect to")
	driverSocket := flag.String("driver-socket", "/driver/csi.sock", "Socket for real CSI driver")
	loggerURL := flag.String("logger-url", "http://logger.default.svc.cluster.local:8080/log", "Logger endpoint URL")

	flag.Parse()

	fmt.Printf("CSI Driver Interceptor Proxy\n")
	fmt.Printf("  Proxy socket: %s\n", *proxySocket)
	fmt.Printf("  Driver socket: %s\n", *driverSocket)
	fmt.Printf("  Logger URL: %s\n", *loggerURL)

	// Remove old socket if exists
	os.Remove(*proxySocket)

	// Connect to real CSI driver
	fmt.Printf("Connecting to real driver at %s...\n", *driverSocket)
	driverConn, err := grpc.Dial(
		fmt.Sprintf("unix://%s", *driverSocket),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		fmt.Printf("Failed to connect to driver: %v\n", err)
		os.Exit(1)
	}
	defer driverConn.Close()

	// Create clients for real driver
	identityClient := csi.NewIdentityClient(driverConn)
	controllerClient := csi.NewControllerClient(driverConn)
	nodeClient := csi.NewNodeClient(driverConn)

	// Create logger and policy checker
	log := logger.NewClient(*loggerURL)
	pol := policy.NewNoOpChecker() // Use NoOp for now, can swap to QuotaChecker

	// Create proxy servers
	identityProxy := proxy.NewIdentityProxy(identityClient)
	controllerProxy := proxy.NewControllerProxy(controllerClient, log, pol)
	nodeProxy := proxy.NewNodeProxy(nodeClient, log, pol)

	// Create gRPC server
	server := grpc.NewServer()
	csi.RegisterIdentityServer(server, identityProxy)
	csi.RegisterControllerServer(server, controllerProxy)
	csi.RegisterNodeServer(server, nodeProxy)

	// Listen on proxy socket
	listener, err := net.Listen("unix", *proxySocket)
	if err != nil {
		fmt.Printf("Failed to listen on %s: %v\n", *proxySocket, err)
		os.Exit(1)
	}

	fmt.Printf("Proxy listening on %s\n", *proxySocket)

	// Handle shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down...")
		server.GracefulStop()
		listener.Close()
		os.Remove(*proxySocket)
	}()

	// Start serving
	if err := server.Serve(listener); err != nil {
		fmt.Printf("Server error: %v\n", err)
		os.Exit(1)
	}
}
