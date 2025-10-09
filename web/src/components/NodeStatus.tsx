import { Node } from '@/hooks/useSystemData';
import { Server, CheckCircle, XCircle, Clock } from 'lucide-react';

interface NodeStatusProps {
  nodes: Node[];
  loading: boolean;
}

export function NodeStatus({ nodes, loading }: NodeStatusProps) {
  const healthyNodes = nodes.filter(node => node.healthy).length;
  const totalNodes = nodes.length;
  const failedNodes = totalNodes - healthyNodes;

  const formatLastHeartbeat = (timestamp: string | undefined) => {
    if (!timestamp) return 'Never';
    try {
      return new Date(timestamp).toLocaleString();
    } catch {
      return 'Invalid';
    }
  };

  return (
    <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <h2 className="text-xl font-semibold text-gray-800 mb-4 flex items-center gap-2">
        🖥️ Storage Nodes
      </h2>
      
      {/* Node Summary */}
      <div className="grid grid-cols-3 gap-4 mb-6">
        <div className="text-center bg-green-50 rounded-lg p-3">
          <div className="text-2xl font-bold text-green-600">
            {loading ? '-' : healthyNodes}
          </div>
          <div className="text-sm text-green-700">Healthy</div>
        </div>
        
        <div className="text-center bg-blue-50 rounded-lg p-3">
          <div className="text-2xl font-bold text-blue-600">
            {loading ? '-' : totalNodes}
          </div>
          <div className="text-sm text-blue-700">Total</div>
        </div>
        
        <div className="text-center bg-red-50 rounded-lg p-3">
          <div className="text-2xl font-bold text-red-600">
            {loading ? '-' : failedNodes}
          </div>
          <div className="text-sm text-red-700">Failed</div>
        </div>
      </div>
      
      {/* Nodes List */}
      <div className="space-y-3 max-h-64 overflow-y-auto">
        {loading ? (
          <div className="text-center text-gray-500 py-4">Loading nodes...</div>
        ) : nodes.length === 0 ? (
          <div className="text-center text-gray-500 py-4">No storage nodes available</div>
        ) : (
          nodes.map((node) => (
            <div
              key={node.id}
              className={`flex items-center justify-between p-3 rounded-lg border-l-4 ${
                node.healthy 
                  ? 'bg-green-50 border-green-400' 
                  : 'bg-red-50 border-red-400'
              }`}
            >
              <div className="flex items-center gap-3">
                <Server className={`w-5 h-5 ${
                  node.healthy ? 'text-green-600' : 'text-red-600'
                }`} />
                <div>
                  <div className="font-medium text-gray-800">{node.id}</div>
                  <div className="text-sm text-gray-600">
                    {node.address}:{node.port}
                  </div>
                  <div className="text-xs text-gray-500 flex items-center gap-1">
                    <Clock className="w-3 h-3" />
                    {formatLastHeartbeat(node.last_heartbeat)}
                  </div>
                </div>
              </div>
              
              <div className="flex items-center gap-2">
                {node.healthy ? (
                  <CheckCircle className="w-5 h-5 text-green-500" />
                ) : (
                  <XCircle className="w-5 h-5 text-red-500" />
                )}
                <span className={`text-xs font-medium px-2 py-1 rounded-full ${
                  node.healthy 
                    ? 'bg-green-100 text-green-800' 
                    : 'bg-red-100 text-red-800'
                }`}>
                  {node.healthy ? 'Healthy' : 'Unhealthy'}
                </span>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}