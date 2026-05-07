import { useCallback, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { uploadFloorPlan } from '@/services/floorplan'
import { useDesignStore } from '@/store/design'
import { useAuthStore } from '@/store/auth'

const ACCEPTED_TYPES = [
  'image/png', 'image/jpeg', 'image/jpg', 'image/webp',
  'application/pdf',
  'image/vnd.dxf', 'image/x-dxf',
]

export default function Upload() {
  const [dragging, setDragging] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [file, setFile] = useState<File | null>(null)
  const setFloorPlan = useDesignStore((s) => s.setFloorPlan)
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const navigate = useNavigate()

  const handleFile = useCallback((f: File) => setFile(f), [])

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    const f = e.dataTransfer.files[0]
    if (f) handleFile(f)
  }, [handleFile])

  const handleUpload = async () => {
    if (!file) return
    setUploading(true)
    try {
      const res: any = await uploadFloorPlan(file)
      setFloorPlan(res.data)
      navigate('/analysis')
    } catch {
      alert('上传失败')
    } finally {
      setUploading(false)
    }
  }

  const formatSize = (bytes: number) => {
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  }

  const getFileIcon = (name: string) => {
    const ext = name.split('.').pop()?.toLowerCase()
    if (ext === 'pdf') return '📄'
    if (ext === 'dxf') return '📐'
    return '🖼️'
  }

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col">
      {/* 顶部导航 */}
      <header className="bg-white border-b border-neutral-200 h-14 flex items-center px-4 shrink-0">
        <div className="flex items-center gap-2.5">
          <div className="w-7 h-7 bg-gradient-to-br from-blue-500 to-sky-500 rounded-lg flex items-center justify-center shadow-sm">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
              <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
            </svg>
          </div>
          <span className="font-semibold text-neutral-900 text-sm">空间设计工作室</span>
        </div>
        <div className="flex-1" />
        <div className="relative group">
          <button className="w-8 h-8 bg-gradient-to-br from-blue-500 to-sky-500 rounded-full flex items-center justify-center text-white text-xs font-medium shadow-sm">
            {user?.nickname?.charAt(0) || user?.phone?.slice(-4) || 'U'}
          </button>
          <div className="absolute right-0 top-full mt-1.5 w-40 bg-white rounded-xl shadow-lg border border-neutral-200 py-1.5 opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all z-50">
            <div className="px-3 py-1.5 text-xs text-neutral-500 border-b border-neutral-100 truncate">
              {user?.phone || user?.nickname || '用户'}
            </div>
            <button
              onClick={() => { logout(); navigate('/login') }}
              className="w-full text-left px-3 py-1.5 text-sm text-red-500 hover:bg-red-50 transition-colors"
            >
              退出登录
            </button>
          </div>
        </div>
      </header>

      <div className="flex-1 flex items-center justify-center p-4">
        <div className="w-full max-w-xl">
          <div className="text-center mb-10">
            <h2 className="text-2xl font-bold text-neutral-900 mb-2">上传户型图</h2>
            <p className="text-neutral-500">支持 CAD 导出图、PDF、JPG / PNG 格式，AI 将自动解析房间信息</p>
          </div>

          <div
            onDragOver={(e) => { e.preventDefault(); setDragging(true) }}
            onDragLeave={() => setDragging(false)}
            onDrop={handleDrop}
            className={`
              border-2 border-dashed rounded-2xl p-12 text-center transition-all duration-200
              ${dragging
                ? 'border-blue-400 bg-blue-50/50 scale-[1.02]'
                : file
                  ? 'border-neutral-200 bg-white'
                  : 'border-neutral-300 bg-white hover:border-blue-300 hover:bg-blue-50/30'
              }
            `}
          >
            {file ? (
              <div className="space-y-4">
                <div className="text-4xl">{getFileIcon(file.name)}</div>
                <div>
                  <div className="text-base font-medium text-neutral-900 break-all">{file.name}</div>
                  <div className="text-sm text-neutral-400 mt-0.5">{formatSize(file.size)}</div>
                </div>
                <div className="flex items-center justify-center gap-3">
                  <button
                    onClick={handleUpload}
                    disabled={uploading}
                    className="px-8 py-3 bg-blue-500 text-white rounded-xl text-sm font-medium hover:bg-blue-600 disabled:opacity-40 disabled:cursor-not-allowed transition-all active:scale-[0.98] shadow-sm shadow-blue-500/20 flex items-center gap-2"
                  >
                    {uploading ? (
                      <>
                        <svg className="animate-spin w-4 h-4" viewBox="0 0 24 24" fill="none">
                          <circle cx="12" cy="12" r="10" stroke="white" strokeWidth="3" strokeDasharray="32" strokeLinecap="round" className="opacity-30" />
                          <circle cx="12" cy="12" r="10" stroke="white" strokeWidth="3" strokeDasharray="32" strokeDashoffset="10" strokeLinecap="round" />
                        </svg>
                        解析中...
                      </>
                    ) : '确认上传'}
                  </button>
                  <button
                    onClick={() => setFile(null)}
                    className="px-4 py-3 text-sm text-neutral-500 hover:text-neutral-700 transition-colors"
                  >
                    重新选择
                  </button>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <div className="w-16 h-16 bg-neutral-100 rounded-2xl flex items-center justify-center mx-auto">
                  <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-400">
                    <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                    <polyline points="17 8 12 3 7 8" />
                    <line x1="12" y1="3" x2="12" y2="15" />
                  </svg>
                </div>
                <div>
                  <p className="text-neutral-600 font-medium">将户型图拖拽到此处</p>
                  <p className="text-sm text-neutral-400 mt-1">或</p>
                </div>
                <label className="inline-block px-6 py-2.5 bg-blue-500 text-white rounded-xl text-sm font-medium cursor-pointer hover:bg-blue-600 transition-colors active:scale-[0.98] shadow-sm shadow-blue-500/20">
                  选择文件
                  <input
                    type="file"
                    accept={ACCEPTED_TYPES.join(',')}
                    onChange={(e) => e.target.files?.[0] && handleFile(e.target.files[0])}
                    className="hidden"
                  />
                </label>
              </div>
            )}
          </div>

          <div className="flex justify-center gap-8 mt-8 text-xs text-neutral-400">
            <span>PNG / JPG / WebP</span>
            <span>PDF</span>
            <span>DXF</span>
          </div>
        </div>
      </div>
    </div>
  )
}
