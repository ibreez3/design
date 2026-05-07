import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useDesignStore } from '@/store/design'
import { sendMessage, getConversation } from '@/services/conversation'
import { generateDesign } from '@/services/design'

const SUGGESTIONS = [
  '我喜欢简约风格，客厅希望宽敞明亮',
  '家里有三口人，需要充足的收纳空间',
  '希望整体色调温暖，偏向日式风格',
  '主卧想要大面积的衣柜和梳妆台',
  '厨房希望开放式设计，带中岛台',
]

export default function Chat() {
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [showSidebar, setShowSidebar] = useState(false)
  const messages = useDesignStore((s) => s.messages)
  const addMessage = useDesignStore((s) => s.addMessage)
  const conversation = useDesignStore((s) => s.conversation)
  const floorPlan = useDesignStore((s) => s.floorPlan)
  const addDesign = useDesignStore((s) => s.addDesign)
  const bottomRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const navigate = useNavigate()

  useEffect(() => {
    bottomRef.current?.scrollIntoView()
  }, [messages])

  useEffect(() => {
    if (conversation) {
      getConversation(conversation.id).then((res: any) => {
        if (res.data?.messages?.length) {
          useDesignStore.getState().setMessages(res.data.messages)
        }
      }).catch(() => {})
    }
  }, [])

  const handleSend = async () => {
    if (!input.trim() || !conversation || sending) return
    const content = input.trim()
    setInput('')
    setSending(true)

    addMessage({
      id: Date.now(),
      conversation_id: conversation.id,
      role: 'user',
      content,
      images: [],
      created_at: new Date().toISOString(),
    })

    setTimeout(() => {
      bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
    }, 50)

    try {
      const res: any = await sendMessage(conversation.id, content)
      addMessage(res.data)
      setTimeout(() => {
        bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
      }, 50)
    } catch {
      alert('发送失败')
    } finally {
      setSending(false)
    }
  }

  const handleGeneratePreview = async () => {
    if (!conversation) return
    try {
      const res: any = await generateDesign(conversation.id, 'preview')
      addDesign(res.data)
      navigate('/preview')
    } catch {
      alert('生成失败')
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  const formatTime = (ts: string) => {
    const d = new Date(ts)
    return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }

  return (
    <div className="min-h-screen bg-neutral-50 flex">
      {/* 侧边栏遮罩 */}
      {showSidebar && (
        <div className="fixed inset-0 bg-black/20 z-20 lg:hidden" onClick={() => setShowSidebar(false)} />
      )}

      {/* 左侧边栏 */}
      <aside className={`
        fixed lg:static inset-y-0 left-0 z-30 w-72 bg-white border-r border-neutral-200 flex flex-col
        transition-transform lg:translate-x-0
        ${showSidebar ? 'translate-x-0' : '-translate-x-full'}
      `}>
        <div className="p-5 border-b border-neutral-100">
          <div className="flex items-center justify-between mb-4">
            <h2 className="font-semibold text-neutral-900">设计对话</h2>
            <button
              onClick={() => setShowSidebar(false)}
              className="lg:hidden p-1 text-neutral-400 hover:text-neutral-600"
            >
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                <line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" />
              </svg>
            </button>
          </div>
          {floorPlan && (
            <div className="space-y-3">
              <div className="flex items-center gap-2 text-sm text-neutral-500">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                  <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
                </svg>
                <span className="truncate">{floorPlan.original_filename}</span>
              </div>
              {floorPlan.parsed_data?.type && (
                <div className="flex flex-wrap gap-1.5">
                  {floorPlan.parsed_data.rooms?.slice(0, 4).map((r, i) => (
                    <span key={i} className="px-2 py-0.5 bg-neutral-100 text-neutral-600 rounded-md text-xs">
                      {r.name} {r.area}m²
                    </span>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>

        <div className="flex-1 overflow-y-auto p-5">
          <p className="text-xs text-neutral-400 uppercase tracking-wider mb-3">快捷操作</p>
          <div className="space-y-1.5">
            <button
              onClick={handleGeneratePreview}
              className="w-full text-left px-3 py-2.5 rounded-lg text-sm text-neutral-600 hover:bg-neutral-50 hover:text-neutral-900 transition-colors flex items-center gap-2.5"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
              </svg>
              生成预览图
            </button>
            <button
              onClick={() => navigate('/upload')}
              className="w-full text-left px-3 py-2.5 rounded-lg text-sm text-neutral-600 hover:bg-neutral-50 hover:text-neutral-900 transition-colors flex items-center gap-2.5"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /><polyline points="17 8 12 3 7 8" /><line x1="12" y1="3" x2="12" y2="15" />
              </svg>
              重新上传户型图
            </button>
          </div>

          {messages.length > 0 && (
            <>
              <p className="text-xs text-neutral-400 uppercase tracking-wider mt-6 mb-3">对话统计</p>
              <div className="space-y-2 text-sm text-neutral-500">
                <div className="flex justify-between">
                  <span>消息数</span>
                  <span className="font-medium text-neutral-700">{messages.length}</span>
                </div>
              </div>
            </>
          )}
        </div>
      </aside>

      {/* 主对话区 */}
      <main className="flex-1 flex flex-col min-w-0">
        {/* 顶栏 */}
        <header className="bg-white border-b border-neutral-200 px-4 h-14 flex items-center shrink-0">
          <button
            onClick={() => setShowSidebar(true)}
            className="lg:hidden p-1.5 -ml-1.5 mr-2 text-neutral-500 hover:text-neutral-700"
          >
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round">
              <line x1="3" y1="6" x2="21" y2="6" /><line x1="3" y1="12" x2="21" y2="12" /><line x1="3" y1="18" x2="21" y2="18" />
            </svg>
          </button>
          <div className="flex items-center gap-2.5 flex-1 min-w-0">
            <div className="w-7 h-7 bg-gradient-to-br from-amber-400 to-orange-500 rounded-lg flex items-center justify-center shadow-sm shrink-0">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
                <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
              </svg>
            </div>
            <div className="truncate">
              <h3 className="text-sm font-semibold text-neutral-900 truncate">AI 设计助手</h3>
              <p className="text-xs text-neutral-400">在线</p>
            </div>
          </div>
          <button
            onClick={handleGeneratePreview}
            className="hidden sm:flex items-center gap-1.5 px-3.5 py-1.5 bg-neutral-900 text-white rounded-lg text-sm font-medium hover:bg-neutral-800 transition-colors active:scale-[0.98]"
          >
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
            </svg>
            生成预览
          </button>
        </header>

        {/* 消息列表 */}
        <div className="flex-1 overflow-y-auto">
          {messages.length === 0 ? (
            /* 欢迎页 */
            <div className="flex flex-col items-center justify-center min-h-full px-4 py-12">
              <div className="w-16 h-16 bg-gradient-to-br from-amber-400 to-orange-500 rounded-2xl flex items-center justify-center shadow-lg shadow-amber-500/20 mb-6">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="1.5" strokeLinecap="round">
                  <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
                </svg>
              </div>
              <h2 className="text-xl font-bold text-neutral-900 mb-2">开始设计您的理想空间</h2>
              <p className="text-neutral-500 text-center max-w-md mb-8">
                告诉 AI 您的需求，包括风格偏好、家庭成员、功能需求等，
                <br className="hidden sm:block" />
                AI 将为您生成个性化的设计方案。
              </p>
              <div className="w-full max-w-lg space-y-2">
                <p className="text-xs text-neutral-400 font-medium px-1">试试这样说：</p>
                {SUGGESTIONS.map((s, i) => (
                  <button
                    key={i}
                    onClick={() => { setInput(s); inputRef.current?.focus() }}
                    className="w-full text-left px-4 py-3 bg-white border border-neutral-200 rounded-xl text-sm text-neutral-600 hover:border-amber-300 hover:text-neutral-900 hover:shadow-sm transition-all group"
                  >
                    <span className="flex items-center gap-2.5">
                      <span className="w-5 h-5 rounded-full bg-amber-100 text-amber-600 flex items-center justify-center text-xs shrink-0 group-hover:bg-amber-200 transition-colors">
                        {i + 1}
                      </span>
                      {s}
                    </span>
                  </button>
                ))}
              </div>
            </div>
          ) : (
            /* 消息列表 */
            <div className="max-w-3xl mx-auto px-4 py-6 space-y-6">
              {messages.map((msg, i) => {
                const isUser = msg.role === 'user'
                const showAvatar = !isUser && (i === 0 || messages[i - 1]?.role !== 'assistant')
                return (
                  <div key={msg.id} className={`flex gap-3 ${isUser ? 'justify-end' : ''}`}>
                    {!isUser && showAvatar && (
                      <div className="w-8 h-8 bg-gradient-to-br from-amber-400 to-orange-500 rounded-xl flex items-center justify-center shadow-sm shrink-0 mt-0.5">
                        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
                          <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
                        </svg>
                      </div>
                    )}
                    {!isUser && !showAvatar && <div className="w-8 shrink-0" />}
                    <div className={`max-w-[75%] ${isUser ? 'order-1' : ''}`}>
                      <div className={`
                        px-4 py-3 rounded-2xl text-[15px] leading-relaxed
                        ${isUser
                          ? 'bg-neutral-900 text-white rounded-br-md'
                          : 'bg-white border border-neutral-200 text-neutral-800 rounded-bl-md shadow-sm'
                        }
                      `}>
                        <p className="whitespace-pre-wrap">{msg.content}</p>
                      </div>
                      <p className={`text-[11px] text-neutral-400 mt-1 ${isUser ? 'text-right mr-1' : 'ml-1'}`}>
                        {formatTime(msg.created_at)}
                      </p>
                    </div>
                  </div>
                )
              })}

              {sending && (
                <div className="flex gap-3">
                  <div className="w-8 h-8 bg-gradient-to-br from-amber-400 to-orange-500 rounded-xl flex items-center justify-center shadow-sm shrink-0">
                    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
                      <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
                    </svg>
                  </div>
                  <div className="bg-white border border-neutral-200 rounded-2xl rounded-bl-md shadow-sm px-4 py-3">
                    <div className="flex gap-1">
                      <span className="w-2 h-2 bg-neutral-300 rounded-full animate-bounce" style={{ animationDelay: '0ms' }} />
                      <span className="w-2 h-2 bg-neutral-300 rounded-full animate-bounce" style={{ animationDelay: '150ms' }} />
                      <span className="w-2 h-2 bg-neutral-300 rounded-full animate-bounce" style={{ animationDelay: '300ms' }} />
                    </div>
                  </div>
                </div>
              )}

              <div ref={bottomRef} />
            </div>
          )}
        </div>

        {/* 输入区 */}
        <div className="bg-white border-t border-neutral-200 px-4 py-3 shrink-0">
          <div className="max-w-3xl mx-auto flex gap-3 items-end">
            <textarea
              ref={inputRef}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="描述你的设计想法... (Enter 发送，Shift+Enter 换行)"
              rows={1}
              className="flex-1 px-4 py-3 bg-neutral-50 border border-neutral-200 rounded-2xl text-[15px] placeholder:text-neutral-400 focus:outline-none focus:ring-2 focus:ring-amber-500/20 focus:border-amber-500 resize-none transition-all min-h-[48px] max-h-[120px]"
              onInput={(e) => {
                const t = e.currentTarget
                t.style.height = 'auto'
                t.style.height = Math.min(t.scrollHeight, 120) + 'px'
              }}
            />
            <button
              onClick={handleSend}
              disabled={sending || !input.trim()}
              className="shrink-0 w-12 h-12 bg-neutral-900 text-white rounded-2xl flex items-center justify-center hover:bg-neutral-800 disabled:opacity-30 disabled:cursor-not-allowed transition-all active:scale-95"
            >
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <line x1="22" y1="2" x2="11" y2="13" /><polygon points="22 2 15 22 11 13 2 9 22 2" />
              </svg>
            </button>
          </div>
          <p className="text-[11px] text-neutral-400 text-center mt-2 max-w-3xl mx-auto">
            AI 生成的设计方案仅供参考，具体以实际测量为准
          </p>
        </div>
      </main>
    </div>
  )
}
