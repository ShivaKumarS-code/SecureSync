import { useState, useEffect } from 'react';
import { ScrollText, AlertCircle, CheckCircle, Info, AlertTriangle } from 'lucide-react';

interface LogEntry {
  id: string;
  timestamp: string;
  level: 'info' | 'success' | 'warning' | 'error';
  message: string;
  component?: string;
  operation?: string;
}

export function SystemLogs() {
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [maxLogs] = useState(50);

  const addLog = (level: LogEntry['level'], message: string, component?: string, operation?: string) => {
    const newLog: LogEntry = {
      id: Date.now().toString(),
      timestamp: new Date().toLocaleTimeString(),
      level,
      message,
      component,
      operation
    };

    setLogs(prevLogs => {
      const updatedLogs = [newLog, ...prevLogs];
      return updatedLogs.slice(0, maxLogs);
    });
  };

  // Simulate some initial logs
  useEffect(() => {
    addLog('info', 'Dashboard initialized successfully', 'dashboard', 'init');
    addLog('success', 'Connected to coordinator service', 'api', 'connect');
    addLog('info', 'Auto-refresh enabled (5s interval)', 'dashboard', 'config');
  }, []);

  // Listen for system events (this would be replaced with actual event listeners)
  useEffect(() => {
    const interval = setInterval(() => {
      // Simulate random log entries
      const messages = [
        { level: 'info' as const, message: 'Health check completed', component: 'health' },
        { level: 'success' as const, message: 'Metrics updated successfully', component: 'metrics' },
        { level: 'info' as const, message: 'Node status refreshed', component: 'nodes' },
      ];
      
      const randomMessage = messages[Math.floor(Math.random() * messages.length)];
      if (Math.random() > 0.7) { // 30% chance to add a log
        addLog(randomMessage.level, randomMessage.message, randomMessage.component);
      }
    }, 10000); // Every 10 seconds

    return () => clearInterval(interval);
  }, []);

  const getLogIcon = (level: LogEntry['level']) => {
    switch (level) {
      case 'success':
        return <CheckCircle className="w-4 h-4 text-green-500" />;
      case 'warning':
        return <AlertTriangle className="w-4 h-4 text-yellow-500" />;
      case 'error':
        return <AlertCircle className="w-4 h-4 text-red-500" />;
      default:
        return <Info className="w-4 h-4 text-blue-500" />;
    }
  };

  const getLogColor = (level: LogEntry['level']) => {
    switch (level) {
      case 'success':
        return 'text-green-700 bg-green-50 border-green-200';
      case 'warning':
        return 'text-yellow-700 bg-yellow-50 border-yellow-200';
      case 'error':
        return 'text-red-700 bg-red-50 border-red-200';
      default:
        return 'text-blue-700 bg-blue-50 border-blue-200';
    }
  };

  return (
    <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
      <h2 className="text-xl font-semibold text-gray-800 mb-4 flex items-center gap-2">
        📋 Recent Activity
      </h2>
      
      <div className="bg-gray-900 rounded-lg p-4 max-h-80 overflow-y-auto">
        <div className="space-y-2">
          {logs.length === 0 ? (
            <div className="text-center text-gray-400 py-4">
              <ScrollText className="w-8 h-8 mx-auto mb-2 opacity-50" />
              No recent activity
            </div>
          ) : (
            logs.map((log) => (
              <div
                key={log.id}
                className={`flex items-start gap-3 p-3 rounded-lg border ${getLogColor(log.level)}`}
              >
                <div className="flex-shrink-0 mt-0.5">
                  {getLogIcon(log.level)}
                </div>
                
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <span className="text-xs font-mono text-gray-600">
                      {log.timestamp}
                    </span>
                    {log.component && (
                      <span className="text-xs px-2 py-0.5 bg-gray-200 text-gray-700 rounded">
                        {log.component}
                      </span>
                    )}
                    {log.operation && (
                      <span className="text-xs px-2 py-0.5 bg-gray-100 text-gray-600 rounded">
                        {log.operation}
                      </span>
                    )}
                  </div>
                  <div className="text-sm font-medium">
                    {log.message}
                  </div>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
      
      <div className="mt-4 text-xs text-gray-500 text-center">
        Showing last {logs.length} of {maxLogs} entries • Auto-refresh enabled
      </div>
    </div>
  );
}