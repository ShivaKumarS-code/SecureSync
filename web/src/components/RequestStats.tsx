import { Metrics } from '@/hooks/useSystemData';
import { Globe, TrendingUp } from 'lucide-react';

interface RequestStatsProps {
  metrics: Metrics | null;
  loading: boolean;
}

export function RequestStats({ metrics, loading }: RequestStatsProps) {
  const getStatusColor = (status: string) => {
    const code = parseInt(status);
    if (code >= 200 && code < 300) return 'text-green-600 bg-green-100';
    if (code >= 300 && code < 400) return 'text-blue-600 bg-blue-100';
    if (code >= 400 && code < 500) return 'text-orange-600 bg-orange-100';
    if (code >= 500) return 'text-red-600 bg-red-100';
    return 'text-gray-600 bg-gray-100';
  };

  const getMethodColor = (method: string) => {
    switch (method.toUpperCase()) {
      case 'GET': return 'text-blue-600 bg-blue-100';
      case 'POST': return 'text-green-600 bg-green-100';
      case 'PUT': return 'text-orange-600 bg-orange-100';
      case 'DELETE': return 'text-red-600 bg-red-100';
      default: return 'text-gray-600 bg-gray-100';
    }
  };

  return (
    <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <h2 className="text-xl font-semibold text-gray-800 mb-4 flex items-center gap-2">
        🌐 Request Statistics
      </h2>
      
      {/* Total Requests */}
      <div className="bg-gradient-to-r from-blue-50 to-purple-50 rounded-lg p-4 mb-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Globe className="w-5 h-5 text-blue-600" />
            <span className="font-medium text-gray-700">Total Requests</span>
          </div>
          <div className="text-2xl font-bold text-blue-600">
            {loading ? '-' : (metrics?.total_requests || 0).toLocaleString()}
          </div>
        </div>
      </div>

      {/* Request Methods */}
      <div className="mb-6">
        <h3 className="font-medium text-gray-700 mb-3 flex items-center gap-2">
          <TrendingUp className="w-4 h-4" />
          By Method
        </h3>
        <div className="space-y-2">
          {loading ? (
            <div className="text-center text-gray-500 py-2">Loading...</div>
          ) : metrics?.requests_by_method && Object.keys(metrics.requests_by_method).length > 0 ? (
            Object.entries(metrics.requests_by_method).map(([method, count]) => (
              <div key={method} className="flex items-center justify-between p-2 rounded-lg bg-white/60">
                <span className={`px-2 py-1 rounded text-xs font-medium ${getMethodColor(method)}`}>
                  {method}
                </span>
                <span className="font-semibold text-gray-700">{count.toLocaleString()}</span>
              </div>
            ))
          ) : (
            <div className="text-center text-gray-500 py-2">No data available</div>
          )}
        </div>
      </div>

      {/* Response Codes */}
      <div>
        <h3 className="font-medium text-gray-700 mb-3">Response Codes</h3>
        <div className="space-y-2">
          {loading ? (
            <div className="text-center text-gray-500 py-2">Loading...</div>
          ) : metrics?.requests_by_status && Object.keys(metrics.requests_by_status).length > 0 ? (
            Object.entries(metrics.requests_by_status).map(([status, count]) => (
              <div key={status} className="flex items-center justify-between p-2 rounded-lg bg-white/60">
                <span className={`px-2 py-1 rounded text-xs font-medium ${getStatusColor(status)}`}>
                  {status}
                </span>
                <span className="font-semibold text-gray-700">{count.toLocaleString()}</span>
              </div>
            ))
          ) : (
            <div className="text-center text-gray-500 py-2">No data available</div>
          )}
        </div>
      </div>
    </div>
  );
}