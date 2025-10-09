package repository

import (
	"distributed-backup-recovery/internal/database"
	"distributed-backup-recovery/internal/models"
	"time"
)

// NodeRepository handles storage node-related database operations
type NodeRepository struct {
	db *database.DB
}

// NewNodeRepository creates a new node repository
func NewNodeRepository(db *database.DB) *NodeRepository {
	return &NodeRepository{db: db}
}

// RegisterNode registers or updates a storage node
func (r *NodeRepository) RegisterNode(node *models.StorageNode) error {
	nodeRecord := database.NodeRecord{
		ID:            node.ID,
		Address:       node.Address,
		Port:          node.Port,
		StorageType:   node.StorageType,
		Status:        node.Status,
		LastHeartbeat: node.LastHeartbeat,
	}

	return r.db.CreateOrUpdateNode(nodeRecord)
}

// GetNodeByID retrieves a storage node by its ID
func (r *NodeRepository) GetNodeByID(id string) (*models.StorageNode, error) {
	nodeRecord, err := r.db.GetNodeByID(id)
	if err != nil {
		return nil, err
	}

	node := &models.StorageNode{
		ID:            nodeRecord.ID,
		Address:       nodeRecord.Address,
		Port:          nodeRecord.Port,
		StorageType:   nodeRecord.StorageType,
		Status:        nodeRecord.Status,
		LastHeartbeat: nodeRecord.LastHeartbeat,
	}

	return node, nil
}

// GetActiveNodes retrieves all active storage nodes
func (r *NodeRepository) GetActiveNodes() ([]models.StorageNode, error) {
	nodeRecords, err := r.db.ListActiveNodes()
	if err != nil {
		return nil, err
	}

	nodes := make([]models.StorageNode, len(nodeRecords))
	for i, nodeRecord := range nodeRecords {
		nodes[i] = models.StorageNode{
			ID:            nodeRecord.ID,
			Address:       nodeRecord.Address,
			Port:          nodeRecord.Port,
			StorageType:   nodeRecord.StorageType,
			Status:        nodeRecord.Status,
			LastHeartbeat: nodeRecord.LastHeartbeat,
		}
	}

	return nodes, nil
}

// GetAllNodes retrieves all storage nodes regardless of status
func (r *NodeRepository) GetAllNodes() ([]models.StorageNode, error) {
	nodeRecords, err := r.db.ListAllNodes()
	if err != nil {
		return nil, err
	}

	nodes := make([]models.StorageNode, len(nodeRecords))
	for i, nodeRecord := range nodeRecords {
		nodes[i] = models.StorageNode{
			ID:            nodeRecord.ID,
			Address:       nodeRecord.Address,
			Port:          nodeRecord.Port,
			StorageType:   nodeRecord.StorageType,
			Status:        nodeRecord.Status,
			LastHeartbeat: nodeRecord.LastHeartbeat,
		}
	}

	return nodes, nil
}

// UpdateNodeStatus updates the status of a storage node
func (r *NodeRepository) UpdateNodeStatus(nodeID, status string) error {
	return r.db.UpdateNodeStatus(nodeID, status)
}

// UpdateNodeHeartbeat updates the last heartbeat timestamp for a node
func (r *NodeRepository) UpdateNodeHeartbeat(nodeID string) error {
	return r.db.UpdateNodeHeartbeat(nodeID)
}

// GetHealthyNodes returns nodes that are considered healthy based on heartbeat age
func (r *NodeRepository) GetHealthyNodes(maxHeartbeatAge time.Duration) ([]models.StorageNode, error) {
	allNodes, err := r.GetActiveNodes()
	if err != nil {
		return nil, err
	}

	var healthyNodes []models.StorageNode
	for _, node := range allNodes {
		if node.IsHealthy(maxHeartbeatAge) {
			healthyNodes = append(healthyNodes, node)
		}
	}

	return healthyNodes, nil
}

// GetNodeStatuses returns the status of all nodes
func (r *NodeRepository) GetNodeStatuses(maxHeartbeatAge time.Duration) ([]models.NodeStatus, error) {
	allNodes, err := r.GetAllNodes()
	if err != nil {
		return nil, err
	}

	statuses := make([]models.NodeStatus, len(allNodes))
	for i, node := range allNodes {
		statuses[i] = models.NodeStatus{
			NodeID:        node.ID,
			IsHealthy:     node.IsHealthy(maxHeartbeatAge),
			LastHeartbeat: node.LastHeartbeat,
			DiskUsage:     node.DiskUsage,
		}
	}

	return statuses, nil
}

// RemoveNode removes a storage node from the system
func (r *NodeRepository) RemoveNode(nodeID string) error {
	// First remove all replicas on this node
	err := r.db.DeleteReplicasByNodeID(nodeID)
	if err != nil {
		return err
	}

	// Then remove the node itself
	return r.db.DeleteNode(nodeID)
}

// MarkNodeAsFailed marks a node as failed
func (r *NodeRepository) MarkNodeAsFailed(nodeID string) error {
	return r.UpdateNodeStatus(nodeID, "failed")
}

// MarkNodeAsActive marks a node as active
func (r *NodeRepository) MarkNodeAsActive(nodeID string) error {
	return r.UpdateNodeStatus(nodeID, "active")
}

// MarkNodeAsInactive marks a node as inactive
func (r *NodeRepository) MarkNodeAsInactive(nodeID string) error {
	return r.UpdateNodeStatus(nodeID, "inactive")
}