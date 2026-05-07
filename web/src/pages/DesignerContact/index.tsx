import { useNavigate } from 'react-router-dom'
import { generateReport } from '@/services/design'
import { useDesignStore } from '@/store/design'

const DESIGNERS = [
  {
    name: '张设计师',
    title: '资深室内设计师 · 8年经验',
    specialty: '现代简约 / 北欧风格',
    wechat: 'zhang_design_01',
    avatar: '👨‍💼',
  },
  {
    name: '李设计师',
    title: '首席空间规划师 · 12年经验',
    specialty: '新中式 / 日式侘寂',
    wechat: 'li_design_02',
    avatar: '👩‍💼',
  },
]

export default function DesignerContact() {
  const conversation = useDesignStore((s) => s.conversation)
  const navigate = useNavigate()

  const handleGenerateReport = async () => {
    if (!conversation) return
    try {
      await generateReport(conversation.id)
      alert('需求报告已生成，设计师将根据报告为您服务')
    } catch {
      alert('报告生成失败')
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
          <span className="font-semibold text-neutral-900 text-sm">联系设计师</span>
        </div>
      </header>

      <div className="flex-1 p-4">
        <div className="max-w-lg mx-auto">
          <div className="text-center mb-8">
            <h2 className="text-xl font-bold text-neutral-900 mb-2">对接专业设计师</h2>
            <p className="text-neutral-500 text-sm">
              AI 生成设计方案后，专业设计师为您深化落地
            </p>
          </div>

          <button
            onClick={handleGenerateReport}
            className="w-full py-3.5 bg-neutral-900 text-white rounded-xl text-[15px] font-medium mb-8 hover:bg-neutral-800 transition-all active:scale-[0.98]"
          >
            生成需求报告并同步给设计师
          </button>

          <div className="space-y-3">
            {DESIGNERS.map((d, i) => (
              <div key={i} className="bg-white rounded-2xl p-5 shadow-sm border border-neutral-200">
                <div className="flex items-center gap-4">
                  <div className="w-14 h-14 bg-neutral-100 rounded-2xl flex items-center justify-center text-2xl shrink-0">
                    {d.avatar}
                  </div>
                  <div className="flex-1 min-w-0">
                    <h3 className="font-semibold text-neutral-900">{d.name}</h3>
                    <p className="text-xs text-neutral-400 mt-0.5">{d.title}</p>
                    <p className="text-sm text-neutral-500 mt-1">{d.specialty}</p>
                  </div>
                </div>
                <div className="mt-4 p-3.5 bg-neutral-50 rounded-xl flex items-center justify-between">
                  <div className="text-sm">
                    <span className="text-neutral-400">微信：</span>
                    <span className="font-medium text-neutral-700 ml-1">{d.wechat}</span>
                  </div>
                  <button
                    onClick={() => navigator.clipboard.writeText(d.wechat)}
                    className="text-xs px-3 py-1.5 bg-white border border-neutral-200 rounded-lg text-neutral-500 hover:text-neutral-700 hover:border-neutral-300 transition-all"
                  >
                    复制
                  </button>
                </div>
              </div>
            ))}
          </div>

          <button
            onClick={() => navigate('/preview')}
            className="w-full mt-6 py-3 text-sm text-neutral-500 hover:text-neutral-700 transition-colors"
          >
            返回设计方案
          </button>
        </div>
      </div>
    </div>
  )
}
