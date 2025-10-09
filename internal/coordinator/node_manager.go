package coordinator

import (
	"context"
	"crypto/sha256"
	storagepb "distributed-backup-recovery/api/proto"
	"distributed-backup-recovery/internal/models"
	"distributed-backup-recovery/internal/repository"
	"distributed-backup-recovery/internal/types"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NodeManager implements the NodeManager interface
type NodeManager struct {
	nodeRepo           *repository.NodeRepository
	healthCheckInterval time.Duration
	maxHeartbeatAge    time.Duration
	grpcTimeout        time.Duration
	mu                 sync.RWMutex
	healthCheckTicker  *time.Ticker
	stopCh             chan struct{}
	nodeConnections    map[string]*grpc.ClientConn
	nodeClients        map[string]storagepb.StorageNodeClient
}

// NewNodeManager creates a new node manager instance
func NewNodeManager(nodeRepo *repository.NodeRepository) *NodeManager {
	return &NodeManager{
		nodeRepo:           nodeRepo,
		healthCheckInterval: 30 * time.Second,
		maxHeartbeatAge:    90 * time.Second,
		grpcTimeout:        10 * time.Second,
		nodeConnections:    make(map[string]*grpc.ClientConn),
		nodeClients:        make(map[string]storagepb.StorageNodeClient),
		stopCh:             make(chan struct{}),
	}
}

// Start begins the periodic health checking
func (nm *NodeManager) Start() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if nm.healthCheckTicker != nil {
		return // Already started
	}

	nm.healthCheckTicker = time.NewTicker(nm.healthCheckInterval)
	go nm.healthCheckLoop()
	log.Println("NodeManager: Started periodic health checks")
}

// Stop stops the periodic health checking and closes connections
func (nm *NodeManager) Stop() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if nm.healthCheckTicker != nil {
		nm.healthCheckTicker.Stop()
		nm.healthCheckTicker = nil
	}

	close(nm.stopCh)

	// Close all gRPC connections
	for nodeID, conn := range nm.nodeConnections {
		if err := conn.Close(); err != nil {
			log.Printf("NodeManager: Error closing connection to node %s: %v", nodeID, err)
		}
	}
	nm.nodeConnections = make(map[string]*grpc.ClientConn)
	nm.nodeClients = make(map[string]storagepb.StorageNodeClient)

	log.Println("NodeManager: Stopped")
}

// RegisterNode registers a new storage node
func (nm *NodeManager) RegisterNode(node types.StorageNode) error {
	storageNode := &models.StorageNode{
		ID:            node.ID,
		Address:       node.Address,
		Port:          node.Port,
		StorageType:   node.StorageType,
		Status:        "active",
		LastHeartbeat: time.Now(),
	}

	err := nm.nodeRepo.RegisterNode(storageNode)
	if err != nil {
		return fmt.Errorf("failed to register node %s: %w", node.ID, err)
	}

	// Initialize gRPC connection for the new node
	nm.mu.Lock()
	defer nm.mu.Unlock()
	
	if err := nm.initNodeConnection(storageNode); err != nil {
		log.Printf("NodeManager: Warning - failed to initialize connection to node %s: %v", node.ID, err)
		// Don't return error here as the node is registered, connection will be retried during health checks
	}

	log.Printf("NodeManager: Registered node %s at %s:%d", node.ID, node.Address, node.Port)
	return nil
}

// UnregisterNode removes a storage node from the system
func (nm *NodeManager) UnregisterNode(nodeID string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	// Close gRPC connection if exists
	if conn, exists := nm.nodeConnections[nodeID]; exists {
		conn.Close()
		delete(nm.nodeConnections, nodeID)
		delete(nm.nodeClients, nodeID)
	}

	err := nm.nodeRepo.RemoveNode(nodeID)
	if err != nil {
		return fmt.Errorf("failed to unregister node %s: %w", nodeID, err)
	}

	log.Printf("NodeManager: Unregistered node %s", nodeID)
	return nil
}

// GetAvailableNodes returns all healthy storage nodes
func (nm *NodeManager) GetAvailableNodes() []types.StorageNode {
	nodes, err := nm.nodeRepo.GetHealthyNodes(nm.maxHeartbeatAge)
	if err != nil {
		log.Printf("NodeManager: Error getting healthy nodes: %v", err)
		return []types.StorageNode{}
	}

	result := make([]types.StorageNode, len(nodes))
	for i, node := range nodes {
		result[i] = types.StorageNode{
			ID:          node.ID,
			Address:     node.Address,
			Port:        node.Port,
			StorageType: node.StorageType,
		}
	}

	return result
}

// GetNode retrieves a specific storage node by ID
func (nm *NodeManager) GetNode(nodeID string) (types.StorageNode, error) {
	node, err := nm.nodeRepo.GetNodeByID(nodeID)
	if err != nil {
		return types.StorageNode{}, fmt.Errorf("failed to get node %s: %w", nodeID, err)
	}

	return types.StorageNode{
		ID:          node.ID,
		Address:     node.Address,
		Port:        node.Port,
		StorageType: node.StorageType,
	}, nil
}

// CheckNodeHealth performs a health check on a specific node
func (nm *NodeManager) CheckNodeHealth(nodeID string) types.NodeStatus {
	nm.mu.RLock()
	client, exists := nm.nodeClients[nodeID]
	nm.mu.RUnlock()

	status := types.NodeStatus{
		NodeID:        nodeID,
		IsHealthy:     false,
		LastHeartbeat: time.Now(),
	}

	if !exists {
		// Try to initialize connection
		node, err := nm.nodeRepo.GetNodeByID(nodeID)
		if err != nil {
			status.ErrorMessage = fmt.Sprintf("Node not found: %v", err)
			return status
		}

		nm.mu.Lock()
		err = nm.initNodeConnection(node)
		nm.mu.Unlock()

		if err != nil {
			status.ErrorMessage = fmt.Sprintf("Failed to connect: %v", err)
			nm.nodeRepo.MarkNodeAsFailed(nodeID)
			return status
		}

		nm.mu.RLock()
		client = nm.nodeClients[nodeID]
		nm.mu.RUnlock()
	}

	// Perform health check
	ctx, cancel := context.WithTimeout(context.Background(), nm.grpcTimeout)
	defer cancel()

	startTime := time.Now()
	resp, err := client.HealthCheck(ctx, &storagepb.HealthCheckRequest{})
	responseTime := time.Since(startTime).Milliseconds()

	if err != nil {
		status.ErrorMessage = fmt.Sprintf("Health check failed: %v", err)
		nm.nodeRepo.MarkNodeAsFailed(nodeID)
		
		// Remove failed connection
		nm.mu.Lock()
		if conn, exists := nm.nodeConnections[nodeID]; exists {
			conn.Close()
			delete(nm.nodeConnections, nodeID)
			delete(nm.nodeClients, nodeID)
		}
		nm.mu.Unlock()
		
		return status
	}

	if !resp.Healthy {
		status.ErrorMessage = fmt.Sprintf("Node reports unhealthy: %s", resp.Status)
		nm.nodeRepo.MarkNodeAsFailed(nodeID)
		return status
	}

	// Get additional node status information
	statusResp, err := client.GetNodeStatus(ctx, &storagepb.GetNodeStatusRequest{})
	if err != nil {
		log.Printf("NodeManager: Warning - failed to get detailed status for node %s: %v", nodeID, err)
		// Don't fail the health check for this, basic health check passed
	} else {
		status.DiskUsage = statusResp.DiskUsagePercent
	}

	// Update node as healthy
	status.IsHealthy = true
	status.LastHeartbeat = time.Now()
	nm.nodeRepo.UpdateNodeHeartbeat(nodeID)
	nm.nodeRepo.MarkNodeAsActive(nodeID)

	log.Printf("NodeManager: Health check for node %s: healthy (response time: %dms)", nodeID, responseTime)
	return status
}

// SelectNodesForReplication selects nodes for file replication
func (nm *NodeManager) SelectNodesForReplication(count int) []types.StorageNode {
	availableNodes := nm.GetAvailableNodes()
	
	if len(availableNodes) == 0 {
		log.Println("NodeManager: No available nodes for replication")
		return []types.StorageNode{}
	}

	if len(availableNodes) <= count {
		log.Printf("NodeManager: Requested %d nodes, but only %d available", count, len(availableNodes))
		return availableNodes
	}

	// Use deterministic selection based on current time to ensure some randomness
	// but still be somewhat predictable for testing
	seed := time.Now().UnixNano()
	rng := rand.New(rand.NewSource(seed))
	
	// Shuffle the nodes
	shuffled := make([]types.StorageNode, len(availableNodes))
	copy(shuffled, availableNodes)
	
	for i := len(shuffled) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	selected := shuffled[:count]
	log.Printf("NodeManager: Selected %d nodes for replication: %v", count, getNodeIDs(selected))
	return selected
}

// UpdateNodeStatus updates the status of a storage node
func (nm *NodeManager) UpdateNodeStatus(nodeID string, status types.NodeStatus) error {
	var statusStr string
	if status.IsHealthy {
		statusStr = "active"
	} else {
		statusStr = "failed"
	}

	err := nm.nodeRepo.UpdateNodeStatus(nodeID, statusStr)
	if err != nil {
		return fmt.Errorf("failed to update status for node %s: %w", nodeID, err)
	}

	return nil
}

// GetAllNodeStatuses returns the status of all nodes
func (nm *NodeManager) GetAllNodeStatuses() map[string]types.NodeStatus {
	statuses, err := nm.nodeRepo.GetNodeStatuses(nm.maxHeartbeatAge)
	if err != nil {
		log.Printf("NodeManager: Error getting node statuses: %v", err)
		return make(map[string]types.NodeStatus)
	}

	result := make(map[string]types.NodeStatus)
	for _, status := range statuses {
		result[status.NodeID] = types.NodeStatus{
			NodeID:        status.NodeID,
			IsHealthy:     status.IsHealthy,
			DiskUsage:     status.DiskUsage,
			LastHeartbeat: status.LastHeartbeat,
		}
	}

	return result
}

// initNodeConnection initializes a gRPC connection to a storage node
func (nm *NodeManager) initNodeConnection(node *models.StorageNode) error {
	endpoint := node.GetEndpoint()
	
	// Close existing connection if any
	if conn, exists := nm.nodeConnections[node.ID]; exists {
		conn.Close()
	}

	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to node %s at %s: %w", node.ID, endpoint, err)
	}

	client := storagepb.NewStorageNodeClient(conn)
	
	// Test the connection with a quick health check
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	_, err = client.HealthCheck(ctx, &storagepb.HealthCheckRequest{})
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to verify connection to node %s: %w", node.ID, err)
	}

	nm.nodeConnections[node.ID] = conn
	nm.nodeClients[node.ID] = client
	
	log.Printf("NodeManager: Initialized connection to node %s at %s", node.ID, endpoint)
	return nil
}

// healthCheckLoop runs periodic health checks on all nodes
func (nm *NodeManager) healthCheckLoop() {
	for {
		select {
		case <-nm.healthCheckTicker.C:
			nm.performHealthChecks()
		case <-nm.stopCh:
			return
		}
	}
}

// performHealthChecks checks the health of all registered nodes
func (nm *NodeManager) performHealthChecks() {
	nodes, err := nm.nodeRepo.GetAllNodes()
	if err != nil {
		log.Printf("NodeManager: Error getting nodes for health check: %v", err)
		return
	}

	log.Printf("NodeManager: Performing health checks on %d nodes", len(nodes))
	
	var wg sync.WaitGroup
	for _, node := range nodes {
		wg.Add(1)
		go func(nodeID string) {
			defer wg.Done()
			nm.CheckNodeHealth(nodeID)
		}(node.ID)
	}
	
	wg.Wait()
	log.Println("NodeManager: Health check cycle completed")
}

// Helper function to extract node IDs from a slice of StorageNode
func getNodeIDs(nodes []types.StorageNode) []string {
	ids := make([]string, len(nodes))
	for i, node := range nodes {
		ids[i] = node.ID
	}
	return ids
}

// GenerateNodeID generates a unique node ID based on address and port
func GenerateNodeID(address string, port int) string {
	data := fmt.Sprintf("%s:%d", address, port)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("node-%x", hash[:8])
}

