import { Metrics } from '@/hooks/useSystemData';
import { Upload, Download, AlertTriangle, Clock } from 'lucide-react';

interface FileOperationsProps {
  metrics: Metrics | null;
  loading: boolean;
}

export function FileOperations({ metrics, loading }: FileOperationsProps) {
  const formatDuration = (ms: number) => {
    if (!ms || ms === 0) return '-';
    if (ms < 1000) return `${Math.round(ms)}ms`;
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
    return `${(ms / 60000).toFixed(1)}m`;
  };

  const OperationStat = ({ 
    icon: Icon, 
    value, 
    label, 
    color = 'blue',
    bgColor = 'blue-50'
  }: { 
    icon: any; 
    value: string | number; 
    label: string; 
    color?: string;
    bgColor?: string;
  }) => (
    <div className={`bg-${bgColor} rounded-lg p-4 text-center`}>
      <Icon className={`w-6 h-6 text-${color}-600 mx-auto mb-2`} />
      <div className={`text-2xl font-bold text-${color}-700`}>
        {loading ? '-' : value}
      </div>
      <div className={`text-sm text-${color}-600`}>{label}</div>
    </div>
  );

  return (
    <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <h2 className="text-xl font-semibold text-gray-800 mb-4 flex items-center gap-2">
        📁 File Operations
      </h2>
      
      {/* Operation Counters */}
      <div className="grid grid-cols-2 gap-4 mb-6">
        <OperationStat
          icon={Upload}
          value={metrics?.file_uploads || 0}
          label="Uploads"
          color="green"
          bgColor="green-50"
        />
        
        <OperationStat
          icon={Download}
          value={metrics?.file_downloads || 0}
          label="Downloads"
          color="blue"
          bgColor="blue-50"
        />
        
        <OperationStat
          icon={AlertTriangle}
          value={metrics?.upload_errors || 0}
          label="Upload Errors"
          color="red"
          bgColor="red-50"
        />
        
        <OperationStat
          icon={AlertTriangle}
          value={metrics?.download_errors || 0}
          label="Download Errors"
          color="orange"
          bgColor="orange-50"
        />
      </div>
      
      {/* Performance Metrics */}
      <div className="bg-gradient-to-r from-blue-50 to-purple-50 rounded-lg p-4">
        <h3 className="font-medium text-gray-800 mb-3 flex items-center gap-2">
          <Clock className="w-4 h-4" />
          Performance
        </h3>
        
        <div className="grid grid-cols-1 gap-3">
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-600">Avg Upload Time:</span>
            <span className="font-semibold text-blue-700">
              {loading ? '-' : formatDuration(metrics?.avg_upload_time_ms || 0)}
            </span>
          </div>
          
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-600">Avg Download Time:</span>
            <span className="font-semibold text-purple-700">
              {loading ? '-' : formatDuration(metrics?.avg_download_time_ms || 0)}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}