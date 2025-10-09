import { useState, useRef } from 'react';
import { FileInfo } from '@/hooks/useSystemData';
import {
    Folder,
    Upload,
    Download,
    RefreshCw,
    File,
    Calendar,
    HardDrive,
    Copy,
    AlertCircle
} from 'lucide-react';

interface FileBrowserProps {
    files: FileInfo[];
    loading: boolean;
    onRefresh: () => void;
}

export function FileBrowser({ files, loading, onRefresh }: FileBrowserProps) {
    const [uploading, setUploading] = useState(false);
    const [uploadProgress, setUploadProgress] = useState(0);
    const fileInputRef = useRef<HTMLInputElement>(null);

    const formatBytes = (bytes: number) => {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    };

    const formatDate = (dateString: string) => {
        try {
            return new Date(dateString).toLocaleString();
        } catch {
            return 'Invalid date';
        }
    };

    const handleUpload = async (file: File) => {
        setUploading(true);
        setUploadProgress(0);

        try {
            const formData = new FormData();
            formData.append('file', file);
            formData.append('filename', file.name);

            // Simulate progress
            const progressInterval = setInterval(() => {
                setUploadProgress(prev => {
                    if (prev >= 90) return prev;
                    return prev + Math.random() * 20;
                });
            }, 200);

            const response = await fetch('/api/v1/upload', {
                method: 'POST',
                body: formData,
            });

            clearInterval(progressInterval);
            setUploadProgress(100);

            if (!response.ok) {
                throw new Error(`Upload failed: ${response.statusText}`);
            }

            const result = await response.json();

            if (result.success) {
                setTimeout(() => {
                    onRefresh();
                    setUploading(false);
                    setUploadProgress(0);
                }, 500);
            } else {
                throw new Error(result.message || 'Upload failed');
            }
        } catch (error) {
            console.error('Upload error:', error);
            alert(`Upload failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
            setUploading(false);
            setUploadProgress(0);
        }
    };

    const handleDownload = async (filename: string) => {
        try {
            const response = await fetch(`/api/v1/download/${encodeURIComponent(filename)}`);

            if (!response.ok) {
                throw new Error(`Download failed: ${response.statusText}`);
            }

            const blob = await response.blob();
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            document.body.appendChild(a);
            a.click();
            window.URL.revokeObjectURL(url);
            document.body.removeChild(a);
        } catch (error) {
            console.error('Download error:', error);
            alert(`Download failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
        }
    };

    const handleFileSelect = (event: React.ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];
        if (file) {
            handleUpload(file);
        }
    };

    return (
        <div className="bg-white/80 backdrop-blur-sm rounded-2xl p-6 shadow-lg border border-white/20">
            <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 mb-6">
                <h2 className="text-xl font-semibold text-gray-800 flex items-center gap-2">
                    📂 File Browser
                </h2>

                <div className="flex gap-2">
                    <button
                        onClick={onRefresh}
                        disabled={loading}
                        className="flex items-center gap-2 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                        <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
                        Refresh
                    </button>

                    <button
                        onClick={() => fileInputRef.current?.click()}
                        disabled={uploading}
                        className="flex items-center gap-2 px-4 py-2 bg-green-500 text-white rounded-lg hover:bg-green-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                        <Upload className="w-4 h-4" />
                        Upload File
                    </button>

                    <input
                        ref={fileInputRef}
                        type="file"
                        onChange={handleFileSelect}
                        className="hidden"
                    />
                </div>
            </div>

            {/* Upload Progress */}
            {uploading && (
                <div className="mb-4 bg-blue-50 rounded-lg p-4">
                    <div className="flex items-center justify-between mb-2">
                        <span className="text-sm font-medium text-blue-700">Uploading...</span>
                        <span className="text-sm text-blue-600">{Math.round(uploadProgress)}%</span>
                    </div>
                    <div className="w-full bg-blue-200 rounded-full h-2">
                        <div
                            className="bg-blue-500 h-2 rounded-full transition-all duration-300"
                            style={{ width: `${uploadProgress}%` }}
                        />
                    </div>
                </div>
            )}

            {/* Files List */}
            <div className="space-y-3 max-h-96 overflow-y-auto">
                {loading ? (
                    <div className="text-center text-gray-500 py-8">Loading files...</div>
                ) : files.length === 0 ? (
                    <div className="text-center text-gray-500 py-8">
                        <Folder className="w-12 h-12 mx-auto mb-2 text-gray-300" />
                        No files stored
                    </div>
                ) : (
                    files.map((file) => (
                        <div
                            key={file.filename}
                            className="flex items-center justify-between p-4 bg-white/60 rounded-lg border border-white/30 hover:bg-white/80 transition-colors"
                        >
                            <div className="flex items-center gap-3 flex-1 min-w-0">
                                <File className="w-5 h-5 text-blue-500 flex-shrink-0" />
                                <div className="min-w-0 flex-1">
                                    <div className="font-medium text-gray-800 truncate">
                                        {file.filename}
                                    </div>
                                    <div className="flex items-center gap-4 text-sm text-gray-600 mt-1">
                                        <span className="flex items-center gap-1">
                                            <HardDrive className="w-3 h-3" />
                                            {formatBytes(file.file_size)}
                                        </span>
                                        <span className="flex items-center gap-1">
                                            <Copy className="w-3 h-3" />
                                            {file.replica_count || 0} replicas
                                        </span>
                                        <span className="flex items-center gap-1">
                                            <Calendar className="w-3 h-3" />
                                            {formatDate(file.created_at)}
                                        </span>
                                    </div>
                                </div>
                            </div>

                            <div className="flex items-center gap-2 flex-shrink-0">
                                {(file.replica_count || 0) === 0 && (
                                    <div title="No replicas available">
                                        <AlertCircle className="w-4 h-4 text-red-500" />
                                    </div>
                                )}
                                <button
                                    onClick={() => handleDownload(file.filename)}
                                    className="flex items-center gap-1 px-3 py-1 bg-blue-500 text-white text-sm rounded hover:bg-blue-600 transition-colors"
                                >
                                    <Download className="w-3 h-3" />
                                    Download
                                </button>
                            </div>
                        </div>
                    ))
                )}
            </div>
        </div>
    );
}