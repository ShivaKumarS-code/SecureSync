'use client';

import { useState, useEffect } from 'react';
import { SystemOverview } from '@/components/SystemOverview';
import { NodeStatus } from '@/components/NodeStatus';
import { FileOperations } from '@/components/FileOperations';
import { FileBrowser } from '@/components/FileBrowser';
import { RequestStats } from '@/components/RequestStats';
import { SystemLogs } from '@/components/SystemLogs';
import { Header } from '@/components/Header';
import { useSystemData } from '@/hooks/useSystemData';

export default function Dashboard() {
  const { 
    systemStatus, 
    metrics, 
    nodes, 
    files, 
    loading, 
    error,
    refreshData 
  } = useSystemData();

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <div className="container mx-auto px-4 py-6 max-w-7xl">
        <Header systemStatus={systemStatus} />
        
        <div className="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-6 mt-6">
          {/* System Overview */}
          <div className="xl:col-span-1">
            <SystemOverview metrics={metrics} loading={loading} />
          </div>
          
          {/* Node Status */}
          <div className="xl:col-span-1">
            <NodeStatus nodes={nodes} loading={loading} />
          </div>
          
          {/* File Operations */}
          <div className="xl:col-span-1">
            <FileOperations metrics={metrics} loading={loading} />
          </div>
          
          {/* File Browser - spans 2 columns */}
          <div className="lg:col-span-2 xl:col-span-2">
            <FileBrowser files={files} loading={loading} onRefresh={refreshData} />
          </div>
          
          {/* Request Stats */}
          <div className="xl:col-span-1">
            <RequestStats metrics={metrics} loading={loading} />
          </div>
          
          {/* System Logs - spans full width */}
          <div className="lg:col-span-2 xl:col-span-3">
            <SystemLogs />
          </div>
        </div>
        
        {error && (
          <div className="fixed bottom-4 right-4 bg-red-500 text-white px-4 py-2 rounded-lg shadow-lg">
            Error: {error}
          </div>
        )}
      </div>
    </div>
  );
}