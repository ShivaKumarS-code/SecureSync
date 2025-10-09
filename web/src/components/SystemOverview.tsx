import { Metrics } from '@/hooks/useSystemData';
import { Files, Copy, HardDrive, Clock } from 'lucide-react';

interface SystemOverviewProps {
  metrics: Metrics | null;
  loading: boolean;
}

export function SystemOverview({ metrics, loading }: SystemOverviewProps) {
  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const MetricCard = ({ 
    icon: Icon, 
    value, 
    label, 
    color = 'blue' 
  }: { 
    icon: any; 
    value: string | number; 
    label: string; 
    color?: string;
  }) => (
    <div className="bg-white/60 rounded-xl p-4 border border-white/30">
      <div className="flex items-center gap-3">
        <div className={`p-2 rounded-lg bg-${color}-100`}>
          <Icon className={`w-5 h-5 text-${color}-600`} />
        </div>
        <div>
          <div className="text-2xl font-bold text-gray-800">
            {loading ? '-' : value}
          </div>
          <div className="text-sm text-gray-600">{label}</div>
        </div>
      </div>
    </div>
  );

  return (
    <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <h2 className="text-xl font-semibold text-gray-800 mb-4 flex items-center gap-2">
        📊 System Overview
      </h2>
      
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <MetricCard
          icon={Files}
          value={metrics?.total_files || 0}
          label="Total Files"
          color="blue"
        />
        
        <MetricCard
          icon={Copy}
          value={metrics?.total_replicas || 0}
          label="Total Replicas"
          color="green"
        />
        
        <MetricCard
          icon={HardDrive}
          value={formatBytes(metrics?.storage_usage_bytes || 0)}
          label="Storage Used"
          color="purple"
        />
        
        <MetricCard
          icon={Clock}
          value={metrics?.uptime || '-'}
          label="Uptime"
          color="orange"
        />
      </div>
    </div>
  );
}