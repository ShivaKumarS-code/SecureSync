import { useState, useEffect, useCallback } from 'react';

export interface SystemStatus {
  healthy: boolean;
  total_nodes: number;
  healthy_nodes: number;
  failed_nodes: number;
  file_count: number;
  uptime: string;
  timestamp: string;
  service: string;
  version: string;
  nodes?: NodeDetail[];
}

export interface NodeDetail {
  node_id: string;
  healthy: boolean;
  disk_usage: number;
  last_heartbeat: string;
}

export interface Node {
  id: string;
  address: string;
  port: number;
  storage_type: string;
  healthy: boolean;
  disk_usage?: number;
  last_heartbeat?: string;
}

export interface FileInfo {
  filename: string;
  original_name: string;
  file_size: number;
  created_at: string;
  replica_count: number;
  version_count: number;
  file_hash: string;
}

export interface Metrics {
  file_uploads: number;
  file_downloads: number;
  file_deletes: number;
  upload_errors: number;
  download_errors: number;
  delete_errors: number;
  active_nodes: number;
  healthy_nodes: number;
  failed_nodes: number;
  total_files: number;
  total_replicas: number;
  storage_usage_bytes: number;
  avg_upload_time_ms: number;
  avg_download_time_ms: number;
  start_time: string;
  uptime: string;
  total_requests: number;
  requests_by_method: Record<string, number>;
  requests_by_status: Record<string, number>;
}

const API_BASE = '/api/v1';

export function useSystemData() {
  const [systemStatus, setSystemStatus] = useState<SystemStatus | null>(null);
  const [metrics, setMetrics] = useState<Metrics | null>(null);
  const [nodes, setNodes] = useState<Node[]>([]);
  const [files, setFiles] = useState<FileInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchSystemStatus = useCallback(async () => {
    try {
      const response = await fetch(`${API_BASE}/health`);
      if (!response.ok) throw new Error('Failed to fetch system status');
      const data = await response.json();
      setSystemStatus(data);
    } catch (err) {
      console.error('Error fetching system status:', err);
      setError(err instanceof Error ? err.message : 'Unknown error');
    }
  }, []);

  const fetchMetrics = useCallback(async () => {
    try {
      const response = await fetch(`${API_BASE}/metrics`);
      if (!response.ok) throw new Error('Failed to fetch metrics');
      const data = await response.json();
      if (data.success) {
        setMetrics(data.metrics);
      }
    } catch (err) {
      console.error('Error fetching metrics:', err);
    }
  }, []);

  const fetchNodes = useCallback(async () => {
    try {
      const response = await fetch(`${API_BASE}/nodes`);
      if (!response.ok) throw new Error('Failed to fetch nodes');
      const data = await response.json();
      if (data.success) {
        setNodes(data.nodes);
      }
    } catch (err) {
      console.error('Error fetching nodes:', err);
    }
  }, []);

  const fetchFiles = useCallback(async () => {
    try {
      const response = await fetch(`${API_BASE}/files`);
      if (!response.ok) throw new Error('Failed to fetch files');
      const data = await response.json();
      if (data.success) {
        setFiles(data.files);
      }
    } catch (err) {
      console.error('Error fetching files:', err);
    }
  }, []);

  const refreshData = useCallback(async () => {
    setLoading(true);
    setError(null);
    
    try {
      await Promise.all([
        fetchSystemStatus(),
        fetchMetrics(),
        fetchNodes(),
        fetchFiles()
      ]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to refresh data');
    } finally {
      setLoading(false);
    }
  }, [fetchSystemStatus, fetchMetrics, fetchNodes, fetchFiles]);

  // Initial load
  useEffect(() => {
    refreshData();
  }, [refreshData]);

  // Auto-refresh every 5 seconds
  useEffect(() => {
    const interval = setInterval(() => {
      fetchSystemStatus();
      fetchMetrics();
      fetchNodes();
    }, 5000);

    return () => clearInterval(interval);
  }, [fetchSystemStatus, fetchMetrics, fetchNodes]);

  return {
    systemStatus,
    metrics,
    nodes,
    files,
    loading,
    error,
    refreshData
  };
}