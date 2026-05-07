import { useEffect, useState, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import FilePreview from '@/components/FilePreview'
import { useDesignStore } from '@/store/design'
import { createConversation } from '@/services/conversation'
import { getFloorPlan } from '@/services/floorplan'
import type { RoomInfo } from '@/types'

const ROOM_ICONS: Record<string, string> = {
  '客厅': '🛋️', '主卧': '🛏️', '次卧': '🛌', '卧室': '🛏️',
  '厨房': '🍳', '卫生间': '🚿', '浴室': '🛁', '书房': '📚',
  '餐厅': '🍽️', '阳台': '🌿', '玄关': '🚪', '走廊': '↔️',
  '客餐厅': '🛋️', '儿子房': '🛏️', '父母房': '🛏️', '多功能房': '📦',
  '主卫': '🚿', '储藏间': '📦',
}

export default function Analysis() {
  const floorPlan = useDesignStore((s) => s.floorPlan)
  const setFloorPlan = useDesignStore((s) => s.setFloorPlan)
  const setConversation = useDesignStore((s) => s.setConversation)
  const [loading, setLoading] = useState(true)
  const [pollCount, setPollCount] = useState(0)
  const navigate = useNavigate()
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null)

  // 轮询后端直到 AI 解析完成
  useEffect(() => {
    if (!floorPlan) {
      navigate('/upload', { replace: true })
      return
    }

    // 如果上传时已经有解析数据，直接显示
    if (floorPlan.parse_status === 'parsed' || floorPlan.parse_status === 'failed') {
      setLoading(false)
      return
    }

    // 轮询获取最新数据
    pollRef.current = setInterval(async () => {
      try {
        const res: any = await getFloorPlan(floorPlan.id)
        const updated = res.data
        if (updated) {
          setFloorPlan(updated)
          if (updated.parse_status === 'parsed' || updated.parse_status === 'failed') {
            setLoading(false)
if (pollRef.current != null) if (pollRef.current != null) clearInterval(pollRef.current)
          }
        }
      } catch {
        // 网络错误，继续轮询
      }
      setPollCount((n) => n + 1)
    }, 1500)

    // 超时保护：30 秒后强制停止
    const timeout = setTimeout(() => {
      setLoading(false)
      if (pollRef.current != null) clearInterval(pollRef.current)
    }, 30000)

    return () => {
      if (pollRef.current != null) clearInterval(pollRef.current)
      clearTimeout(timeout)
    }
  }, [floorPlan?.id])

  const handleStart = async () => {
    if (!floorPlan) return
    try {
      const res: any = await createConversation(floorPlan.id)
      setConversation(res.data)
      navigate('/workspace')
    } catch {
      alert('创建会话失败')
    }
  }

  const rooms: RoomInfo[] = floorPlan?.parsed_data?.rooms || []
  const parsed = floorPlan?.parsed_data
  const hasParsedData = parsed && (rooms.length > 0 || parsed.type || parsed.total_area)
  const isFailed = floorPlan?.parse_status === 'failed'

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-neutral-50">
        <div className="text-center space-y-6">
          <div className="relative w-20 h-20 mx-auto">
            <svg className="w-20 h-20 animate-spin" viewBox="0 0 80 80" fill="none">
              <circle cx="40" cy="40" r="36" stroke="#e5e5e5" strokeWidth="4" />
              <circle cx="40" cy="40" r="36" stroke="url(#g)" strokeWidth="4" strokeLinecap="round" strokeDasharray="226" strokeDashoffset="60" />
              <defs>
                <linearGradient id="g" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop offset="0%" stopColor="#3b82f6" />
                  <stop offset="100%" stopColor="#0ea5e9" />
                </linearGradient>
              </defs>
            </svg>
            <div className="absolute inset-0 flex items-center justify-center">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#3b82f6" strokeWidth="1.5" strokeLinecap="round" className="animate-pulse">
                <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
              </svg>
            </div>
          </div>
          <div>
            <p className="text-neutral-700 font-medium">AI 正在解析您的户型图</p>
            <p className="text-neutral-400 text-sm mt-1">
              {pollCount > 3 ? '大模型响应中，请耐心等待...' : '识别房间布局、面积和朝向...'}
            </p>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col">
      <header className="bg-white border-b border-neutral-200 px-6 h-14 flex items-center shrink-0">
        <div className="flex items-center gap-2.5">
          <div className="w-7 h-7 bg-gradient-to-br from-blue-500 to-sky-500 rounded-lg flex items-center justify-center shadow-sm">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
              <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
            </svg>
          </div>
          <span className="font-semibold text-neutral-900 text-sm">空间设计工作室</span>
        </div>
      </header>

      <div className="flex-1 overflow-y-auto p-4">
        <div className="max-w-3xl mx-auto space-y-6">

          {/* 原始户型图（折叠展示） */}
          {floorPlan?.image_url && (
            <details className="bg-white rounded-2xl shadow-sm border border-neutral-200 overflow-hidden group">
              <summary className="px-5 py-3.5 cursor-pointer hover:bg-neutral-50 transition-colors list-none flex items-center justify-between">
                <span className="text-sm font-medium text-neutral-700 flex items-center gap-2">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-400">
                    <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
                  </svg>
                  原始户型图 — {floorPlan.original_filename}
                </span>
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="text-neutral-400 group-open:rotate-180 transition-transform">
                  <polyline points="6 9 12 15 18 9" />
                </svg>
              </summary>
              <div className="border-t border-neutral-100">
                <FilePreview src={floorPlan.image_url} className="w-full" />
              </div>
            </details>
          )}

          {/* AI 解析结果 */}
          <div className="bg-white rounded-2xl shadow-sm border border-neutral-200 p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-1">
              {isFailed ? (
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-red-500">
                  <circle cx="12" cy="12" r="10" /><line x1="15" y1="9" x2="9" y2="15" /><line x1="9" y1="9" x2="15" y2="15" />
                </svg>
              ) : (
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-blue-500">
                  <path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z" />
                </svg>
              )}
              <h3 className="font-semibold text-neutral-900">AI 解析摘要</h3>
            </div>
            <p className="text-xs text-neutral-400 mb-5">基于您上传的户型图，AI 自动识别以下信息</p>

            {isFailed ? (
              <div className="text-center py-8">
                <div className="w-12 h-12 bg-red-50 rounded-xl flex items-center justify-center mx-auto mb-3">
                  <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-red-400">
                    <circle cx="12" cy="12" r="10" /><line x1="12" y1="8" x2="12" y2="12" /><line x1="12" y1="16" x2="12.01" y2="16" />
                  </svg>
                </div>
                <p className="text-neutral-500 text-sm">AI 解析失败，请重试</p>
                <button
                  onClick={() => navigate('/upload')}
                  className="mt-3 text-sm text-blue-500 hover:text-blue-600"
                >
                  重新上传
                </button>
              </div>
            ) : hasParsedData ? (
              <>
                <div className="grid grid-cols-3 gap-3 mb-5">
                  <div className="bg-blue-50 rounded-xl p-3.5 text-center">
                    <div className="text-2xl font-bold text-blue-600">{rooms.length}</div>
                    <div className="text-xs text-blue-700 mt-0.5">识别房间</div>
                  </div>
                  <div className="bg-blue-50 rounded-xl p-3.5 text-center">
                    <div className="text-2xl font-bold text-blue-600">{parsed.total_area || '-'}</div>
                    <div className="text-xs text-blue-700 mt-0.5">总面积 m²</div>
                  </div>
                  <div className="bg-blue-50 rounded-xl p-3.5 text-center">
                    <div className="text-2xl font-bold text-blue-600">{parsed.floors || 1}</div>
                    <div className="text-xs text-blue-700 mt-0.5">楼层</div>
                  </div>
                </div>

                {rooms.length > 0 && (
                  <div>
                    <p className="text-xs font-medium text-neutral-500 mb-2.5">识别到的房间</p>
                    <div className="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
                      {rooms.map((room, i) => (
                        <div key={i} className="flex items-center gap-3 bg-neutral-50 rounded-xl px-4 py-3 border border-neutral-100">
                          <span className="text-xl">{ROOM_ICONS[room.name] || '📐'}</span>
                          <div>
                            <div className="text-sm font-medium text-neutral-800">{room.name}</div>
                            <div className="text-xs text-neutral-400">{room.area} m²</div>
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

                {parsed.type && (
                  <p className="mt-4 text-sm text-neutral-500 bg-neutral-50 rounded-lg px-3 py-2">
                    户型类型：<span className="text-neutral-700 font-medium">{parsed.type}</span>
                  </p>
                )}
              </>
            ) : (
              <div className="text-center py-8">
                <div className="w-12 h-12 bg-neutral-100 rounded-xl flex items-center justify-center mx-auto mb-3">
                  <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-300">
                    <circle cx="12" cy="12" r="10" /><line x1="12" y1="8" x2="12" y2="12" /><line x1="12" y1="16" x2="12.01" y2="16" />
                  </svg>
                </div>
                <p className="text-neutral-500 text-sm">暂未识别到详细的房间数据</p>
                <p className="text-neutral-400 text-xs mt-1">您可以在设计对话中补充户型信息</p>
              </div>
            )}
          </div>

          {/* 操作按钮 */}
          <button
            onClick={handleStart}
            className="w-full py-3.5 bg-blue-500 text-white rounded-xl text-[15px] font-medium hover:bg-blue-600 transition-all active:scale-[0.98] flex items-center justify-center gap-2 shadow-sm shadow-blue-500/20"
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round">
              <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
            </svg>
            开始设计对话
          </button>

          <p className="text-xs text-neutral-400 text-center">
            在对话中告诉 AI 您的风格偏好、预算和家庭需求，AI 将为您生成设计方案
          </p>
        </div>
      </div>
    </div>
  )
}
