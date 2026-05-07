import { useNavigate } from 'react-router-dom'
import { useDesignStore } from '@/store/design'

export default function Design() {
  const designs = useDesignStore((s) => s.designs)
  const navigate = useNavigate()
  const detailedDesigns = designs.filter((d) => d.type === 'detailed' && d.status === 'completed')

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col">
      <header className="bg-white border-b border-neutral-200 px-4 sm:px-6 h-14 flex items-center justify-between shrink-0">
        <div className="flex items-center gap-2.5">
          <div className="w-7 h-7 bg-gradient-to-br from-amber-400 to-orange-500 rounded-lg flex items-center justify-center shadow-sm">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
              <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
            </svg>
          </div>
          <span className="font-semibold text-neutral-900 text-sm">房间设计详情</span>
        </div>
        <button
          onClick={() => navigate('/preview')}
          className="text-sm text-neutral-500 hover:text-neutral-700 transition-colors"
        >
          返回预览
        </button>
      </header>

      <div className="flex-1 p-4">
        <div className="max-w-4xl mx-auto">
          {detailedDesigns.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-20">
              <div className="w-16 h-16 bg-neutral-100 rounded-2xl flex items-center justify-center mb-4">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-300">
                  <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
                </svg>
              </div>
              <p className="text-neutral-500 font-medium">还没有生成房间细节图</p>
              <p className="text-neutral-400 text-sm mt-1">请先在预览页选择房间生成效果图</p>
              <button
                onClick={() => navigate('/preview')}
                className="mt-6 px-6 py-2.5 bg-neutral-900 text-white rounded-xl text-sm hover:bg-neutral-800 transition-all"
              >
                前往预览
              </button>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-5">
              {detailedDesigns.map((d) => (
                <div key={d.id} className="bg-white rounded-2xl overflow-hidden shadow-sm border border-neutral-200">
                  <div className="relative">
                    <img src={d.image_url} alt={d.room_name || '设计'} className="w-full" />
                    {d.has_watermark && (
                      <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
                        <span className="text-white/15 text-3xl font-bold rotate-[-30deg] tracking-widest">SAMPLE</span>
                      </div>
                    )}
                  </div>
                  <div className="p-4 flex items-center justify-between">
                    <h3 className="font-semibold text-neutral-900">{d.room_name || '房间'}</h3>
                    <span className={`text-xs px-2 py-0.5 rounded-full ${d.has_watermark ? 'bg-neutral-100 text-neutral-500' : 'bg-green-50 text-green-600'}`}>
                      {d.has_watermark ? '预览版' : '正式版'}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
