import { SystemStatus } from '@/hooks/useSystemData';
import { Activity, AlertCircle, CheckCircle } from 'lucide-react';

interface HeaderProps {
  systemStatus: SystemStatus | null;
}

export function Header({ systemStatus }: HeaderProps) {
  const getStatusIcon = () => {
    if (!systemStatus) {
      return <Activity className="w-5 h-5 animate-pulse text-gray-500" />;
    }
    
    if (systemStatus.healthy) {
      return <CheckCircle className="w-5 h-5 text-green-500" />;
    }
    
    return <AlertCircle className="w-5 h-5 text-red-500" />;
  };

  const getStatusText = () => {
    if (!systemStatus) return 'Checking...';
    return systemStatus.healthy ? 'System Healthy' : 'System Unhealthy';
  };

  const getStatusColor = () => {
    if (!systemStatus) return 'text-gray-600';
    return systemStatus.healthy ? 'text-green-600' : 'text-red-600';
  };

  return (
    <header className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h1 className="text-3xl font-bold text-gray-800 flex items-center gap-3">
            🔄 SecureSync
          </h1>
          <p className="text-gray-600 mt-1">Real-time system monitoring dashboard</p>
        </div>
        
        <div className="flex items-center gap-3 bg-white/60 rounded-full px-4 py-2 border border-white/30">
          {getStatusIcon()}
          <span className={`font-semibold ${getStatusColor()}`}>
            {getStatusText()}
          </span>
        </div>
      </div>
      
      {systemStatus && (
        <div className="mt-4 grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
          <div className="text-center">
            <div className="font-semibold text-gray-800">{systemStatus.total_nodes}</div>
            <div className="text-gray-600">Total Nodes</div>
          </div>
          <div className="text-center">
            <div className="font-semibold text-green-600">{systemStatus.healthy_nodes}</div>
            <div className="text-gray-600">Healthy</div>
          </div>
          <div className="text-center">
            <div className="font-semibold text-blue-600">{systemStatus.file_count}</div>
            <div className="text-gray-600">Files</div>
          </div>
          <div className="text-center">
            <div className="font-semibold text-purple-600">{systemStatus.uptime}</div>
            <div className="text-gray-600">Uptime</div>
          </div>
        </div>
      )}
    </header>
  );
}