import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useDesignStore } from '@/store/design'
import { generateDesign, regenerateDesign } from '@/services/design'

const ROOM_SUGGESTIONS = [
  { name: '客厅', icon: '🛋️' },
  { name: '主卧', icon: '🛏️' },
  { name: '次卧', icon: '🛌' },
  { name: '厨房', icon: '🍳' },
  { name: '卫生间', icon: '🛁' },
  { name: '书房', icon: '📚' },
]

export default function Preview() {
  const designs = useDesignStore((s) => s.designs)
  const conversation = useDesignStore((s) => s.conversation)
  const addDesign = useDesignStore((s) => s.addDesign)
  const [feedback, setFeedback] = useState('')
  const [showFeedback, setShowFeedback] = useState<number | null>(null)
  const [generating, setGenerating] = useState<string | null>(null)
  const navigate = useNavigate()

  const previewDesign = designs.find((d) => d.type === 'preview' && d.status === 'completed')

  const handleGenerateRoom = async (room: string) => {
    if (!conversation) return
    setGenerating(room)
    try {
      const res: any = await generateDesign(conversation.id, 'detailed', room)
      addDesign(res.data)
    } catch {
      alert('生成失败')
    } finally {
      setGenerating(null)
    }
  }

  const handleRegenerate = async (designId: number) => {
    if (!feedback.trim()) return
    try {
      await regenerateDesign(designId, feedback)
      setShowFeedback(null)
      setFeedback('')
    } catch {
      alert('重新生成失败')
    }
  }

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col">
      <header className="bg-white border-b border-neutral-200 px-4 sm:px-6 h-14 flex items-center justify-between shrink-0">
        <div className="flex items-center gap-2.5">
          <div className="w-7 h-7 bg-gradient-to-br from-amber-400 to-orange-500 rounded-lg flex items-center justify-center shadow-sm">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
              <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
            </svg>
          </div>
          <span className="font-semibold text-neutral-900 text-sm">设计方案</span>
        </div>
        <button
          onClick={() => navigate('/chat')}
          className="text-sm text-neutral-500 hover:text-neutral-700 transition-colors"
        >
          返回对话
        </button>
      </header>

      <div className="flex-1 p-4">
        <div className="max-w-4xl mx-auto">
          {/* 整体预览 */}
          {previewDesign && (
            <div className="bg-white rounded-2xl overflow-hidden shadow-sm border border-neutral-200 mb-6">
              <div className="p-5 border-b border-neutral-100">
                <h3 className="font-semibold text-neutral-900">整体布局预览</h3>
              </div>
              <div className="relative">
                <img src={previewDesign.image_url} alt="预览" className="w-full" />
                {previewDesign.has_watermark && (
                  <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
                    <span className="text-white/15 text-5xl font-bold rotate-[-30deg] tracking-widest">SAMPLE</span>
                  </div>
                )}
              </div>
              <div className="p-4 flex flex-col sm:flex-row gap-3 justify-center">
                <button
                  onClick={() => setShowFeedback(previewDesign.id)}
                  className="px-6 py-2.5 border border-neutral-200 rounded-xl text-sm text-neutral-600 hover:bg-neutral-50 hover:border-neutral-300 transition-all"
                >
                  不满意，重新生成
                </button>
                <button
                  onClick={() => navigate('/design')}
                  className="px-6 py-2.5 bg-neutral-900 text-white rounded-xl text-sm hover:bg-neutral-800 transition-all active:scale-[0.98]"
                >
                  查看房间细节
                </button>
              </div>

              {showFeedback === previewDesign.id && (
                <div className="px-4 pb-4 space-y-3 border-t border-neutral-100 pt-4">
                  <div>
                    <p className="text-sm font-medium text-neutral-700 mb-1">请说明需要调整的方向</p>
                    <p className="text-xs text-neutral-400">免费重试 1 次，AI 生成的设计无法保证前后完全一致</p>
                  </div>
                  <textarea
                    value={feedback}
                    onChange={(e) => setFeedback(e.target.value)}
                    placeholder="例如：希望客厅色调更温暖，主卧想要更多收纳空间..."
                    className="w-full p-3 bg-neutral-50 border border-neutral-200 rounded-xl text-sm resize-none h-24 focus:outline-none focus:ring-2 focus:ring-amber-500/20 focus:border-amber-500 transition-all"
                  />
                  <button
                    onClick={() => handleRegenerate(previewDesign.id)}
                    disabled={!feedback.trim()}
                    className="px-4 py-2 bg-neutral-900 text-white rounded-lg text-sm hover:bg-neutral-800 disabled:opacity-40 disabled:cursor-not-allowed transition-all"
                  >
                    重新生成
                  </button>
                </div>
              )}
            </div>
          )}

          {/* 房间细节 */}
          <div className="bg-white rounded-2xl p-6 shadow-sm border border-neutral-200 mb-6">
            <h3 className="font-semibold text-neutral-900 mb-2">选择房间查看细节</h3>
            <p className="text-sm text-neutral-400 mb-4">选择房间以生成详细的 AI 设计效果图</p>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-3">
              {ROOM_SUGGESTIONS.map((room) => (
                <button
                  key={room.name}
                  onClick={() => handleGenerateRoom(room.name)}
                  disabled={generating === room.name}
                  className="p-4 bg-neutral-50 rounded-xl border border-neutral-100 hover:border-amber-200 hover:bg-amber-50/50 transition-all text-center disabled:opacity-50"
                >
                  <div className="text-2xl mb-1">{room.icon}</div>
                  <div className="text-sm font-medium text-neutral-700">
                    {generating === room.name ? '生成中...' : room.name}
                  </div>
                </button>
              ))}
            </div>
          </div>

          <div className="text-center">
            <button
              onClick={() => navigate('/designer-contact')}
              className="text-sm text-neutral-500 hover:text-neutral-700 transition-colors"
            >
              还是想要专业设计师？联系我们 →
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
