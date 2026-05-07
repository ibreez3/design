import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useDesignStore } from '@/store/design'
import { useAuthStore } from '@/store/auth'
import { sendMessage, getConversation } from '@/services/conversation'
import { generateDesign, regenerateDesign } from '@/services/design'

const SUGGESTIONS = [
  '我喜欢简约风格，客厅希望宽敞明亮',
  '家里有三口人，需要充足的收纳空间',
  '希望整体色调温暖，偏向日式风格',
  '主卧想要大面积的衣柜和梳妆台',
]

export default function Workspace() {
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [showSidebar, setShowSidebar] = useState(false)
  const [generating, setGenerating] = useState<string | null>(null) // room name or 'preview'
  const [carouselIdx, setCarouselIdx] = useState(0)
  const messages = useDesignStore((s) => s.messages)
  const addMessage = useDesignStore((s) => s.addMessage)
  const conversation = useDesignStore((s) => s.conversation)
  const floorPlan = useDesignStore((s) => s.floorPlan)
  const designs = useDesignStore((s) => s.designs)
  const addDesign = useDesignStore((s) => s.addDesign)
  const bottomRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const navigate = useNavigate()

  // 房间详细效果图列表（只显示 completed 的 detailed 类型）
  const roomDesigns = designs.filter((d) => d.type === 'detailed' && d.status === 'completed')
  const rooms = floorPlan?.parsed_data?.rooms || []

  // 判断某个房间是否已经生成过效果图
  const hasDesign = (roomName: string) =>
    designs.some((d) => d.room_name === roomName && d.type === 'detailed' && d.status === 'completed')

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

  // 加载已有的 designs
  useEffect(() => {
    if (floorPlan?.id) {
      import('@/services/design').then(({ listDesigns }) => {
        listDesigns(floorPlan.id).then((res: any) => {
          if (res.data?.length) {
            useDesignStore.getState().setDesigns(res.data)
          }
        }).catch(() => {})
      })
    }
  }, [floorPlan?.id])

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

    setTimeout(() => bottomRef.current?.scrollIntoView({ behavior: 'smooth' }), 50)

    try {
      const res: any = await sendMessage(conversation.id, content)
      const msg = res.data
      addMessage(msg)
      setTimeout(() => bottomRef.current?.scrollIntoView({ behavior: 'smooth' }), 50)

      // Auto-trigger preview generation if AI returns action
      if (msg.action === 'generate_preview') {
        setGenerating('preview')
        try {
          const genRes: any = await generateDesign(conversation.id, 'preview')
          addDesign(genRes.data)
        } catch {
          // silently fail, user can manually generate
        } finally {
          setGenerating(null)
        }
      }
    } catch {
      alert('发送失败')
    } finally {
      setSending(false)
    }
  }

  // 生成整体预览图
  const handleGeneratePreview = async () => {
    if (!conversation) return
    setGenerating('preview')
    try {
      const res: any = await generateDesign(conversation.id, 'preview')
      addDesign(res.data)
    } catch {
      alert('生成失败')
    } finally {
      setGenerating(null)
    }
  }

  // 重新生成效果图（结构化反馈）
  const handleRegenerate = async (designId: number, feedback: { liked?: string[], disliked?: string[], adjust?: { target: string, instruction: string }[] }) => {
    setGenerating('regenerate')
    try {
      const res: any = await regenerateDesign(designId, JSON.stringify(feedback))
      addDesign(res.data)
    } catch {
      alert('重新生成失败')
    } finally {
      setGenerating(null)
    }
  }

  // 生成单个房间效果图
  const handleGenerateRoom = async (roomName: string) => {
    if (!conversation || hasDesign(roomName)) return
    setGenerating(roomName)
    try {
      const res: any = await generateDesign(conversation.id, 'detailed', roomName)
      addDesign(res.data)
    } catch {
      alert('生成失败')
    } finally {
      setGenerating(null)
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
    const now = new Date()
    const isToday = d.toDateString() === now.toDateString()
    if (isToday) return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    return d.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' }) + ' ' +
      d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col">
      {/* ==================== 顶部导航栏 ==================== */}
      <header className="bg-white border-b border-neutral-200 h-14 flex items-center px-4 shrink-0 z-40">
        <button
          onClick={() => setShowSidebar(!showSidebar)}
          className="lg:hidden p-1.5 -ml-1.5 mr-2 text-neutral-500 hover:text-neutral-700"
        >
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round">
            <line x1="3" y1="6" x2="21" y2="6" /><line x1="3" y1="12" x2="21" y2="12" /><line x1="3" y1="18" x2="21" y2="18" />
          </svg>
        </button>

        <div className="flex items-center gap-2.5 mr-8">
          <div className="w-7 h-7 bg-gradient-to-br from-blue-500 to-sky-500 rounded-lg flex items-center justify-center shadow-sm shrink-0">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
              <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
            </svg>
          </div>
          <span className="font-semibold text-neutral-900 text-sm hidden sm:block">空间设计工作室</span>
        </div>

        <div className="flex-1" />

        <div className="flex items-center gap-1 ml-auto">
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
        </div>
      </header>

      <div className="flex-1 flex min-h-0">
        {/* 移动端侧边栏遮罩 */}
        {showSidebar && (
          <div className="fixed inset-0 bg-black/20 z-20 lg:hidden" onClick={() => setShowSidebar(false)} />
        )}

        {/* ==================== 左侧边栏 ==================== */}
        <aside className={`
          fixed lg:static inset-y-0 left-0 z-30 w-64 bg-white border-r border-neutral-200 flex flex-col
          transition-transform lg:translate-x-0
          ${showSidebar ? 'translate-x-0' : '-translate-x-full'}
        `}>
          <div className="p-4 border-b border-neutral-100">
            <button
              onClick={() => navigate('/upload')}
              className="w-full flex items-center gap-2 px-3 py-2.5 bg-blue-500 text-white rounded-xl text-sm font-medium hover:bg-blue-600 transition-all active:scale-[0.98] shadow-sm shadow-blue-500/20"
            >
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                <line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" />
              </svg>
              新建设计
            </button>
          </div>

          <div className="flex-1 overflow-y-auto">
            {/* 整体预览生成 */}
            <div className="px-4 pt-4 pb-2">
              <p className="text-xs text-neutral-400 font-medium mb-2">整体预览</p>
              <button
                onClick={handleGeneratePreview}
                disabled={generating === 'preview'}
                className="w-full text-left px-3 py-2.5 rounded-lg text-sm transition-all flex items-center gap-2.5
                  bg-neutral-50 text-neutral-600 hover:bg-blue-50 hover:text-blue-600
                  disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                  <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
                </svg>
                {generating === 'preview' ? '生成中...' : '生成整体预览图'}
              </button>
            </div>

            {/* 房间效果图生成 */}
            {rooms.length > 0 && (
              <div className="px-4 pt-2 pb-4">
                <p className="text-xs text-neutral-400 font-medium mb-2">房间效果图</p>
                <div className="space-y-1">
                  {rooms.map((room) => {
                    const done = hasDesign(room.name)
                    const loading = generating === room.name
                    return (
                      <button
                        key={room.name}
                        onClick={() => handleGenerateRoom(room.name)}
                        disabled={done || loading || generating !== null}
                        className={`w-full text-left px-3 py-2.5 rounded-lg text-sm transition-all flex items-center justify-between
                          ${done
                            ? 'bg-green-50 text-green-600 border border-green-100'
                            : loading
                              ? 'bg-blue-50 text-blue-500'
                              : 'bg-neutral-50 text-neutral-600 hover:bg-blue-50 hover:text-blue-600'
                          }
                          disabled:opacity-60 disabled:cursor-not-allowed`}
                      >
                        <span className="truncate">{room.name} {room.area}m²</span>
                        <span className="shrink-0 ml-2">
                          {done ? (
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" className="text-green-500">
                              <polyline points="20 6 9 17 4 12" />
                            </svg>
                          ) : loading ? (
                            <svg className="animate-spin w-4 h-4" viewBox="0 0 24 24" fill="none">
                              <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" strokeDasharray="32" strokeLinecap="round" className="opacity-30" />
                              <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" strokeDasharray="32" strokeDashoffset="10" strokeLinecap="round" />
                            </svg>
                          ) : (
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                              <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
                            </svg>
                          )}
                        </span>
                      </button>
                    )
                  })}
                </div>
              </div>
            )}
          </div>

          <div className="p-4 border-t border-neutral-100">
            <button onClick={() => navigate('/designer-contact')}
              className="w-full text-left px-3 py-2 rounded-lg text-sm text-neutral-500 hover:bg-neutral-50 hover:text-neutral-700 transition-colors flex items-center gap-2">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M23 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" />
              </svg>
              联系设计师
            </button>
          </div>
        </aside>

        {/* ==================== 中间：对话区域 ==================== */}
        <main className="flex-1 flex flex-col min-w-0 border-r border-neutral-200">
          <div className="flex-1 overflow-y-auto">
            {messages.length === 0 ? (
              <div className="flex flex-col items-center justify-center min-h-full px-4 py-12">
                <div className="w-16 h-16 bg-gradient-to-br from-blue-500 to-sky-500 rounded-2xl flex items-center justify-center shadow-lg shadow-blue-500/20 mb-6">
                  <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="1.5" strokeLinecap="round">
                    <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
                  </svg>
                </div>
                <h2 className="text-xl font-bold text-neutral-900 mb-2">开始设计您的理想空间</h2>
                <p className="text-neutral-500 text-center max-w-md mb-8">
                  告诉 AI 您的风格偏好、家庭成员和功能需求，AI 将为您生成设计方案
                </p>
                <div className="w-full max-w-lg space-y-2">
                  <p className="text-xs text-neutral-400 font-medium px-1">试试这样说：</p>
                  {SUGGESTIONS.map((s, i) => (
                    <button
                      key={i}
                      onClick={() => { setInput(s); inputRef.current?.focus() }}
                      className="w-full text-left px-4 py-3 bg-white border border-neutral-200 rounded-xl text-sm text-neutral-600 hover:border-blue-300 hover:text-neutral-900 hover:shadow-sm transition-all group"
                    >
                      <span className="flex items-center gap-2.5">
                        <span className="w-5 h-5 rounded-full bg-blue-100 text-blue-500 flex items-center justify-center text-xs shrink-0">
                          {i + 1}
                        </span>
                        {s}
                      </span>
                    </button>
                  ))}
                </div>
              </div>
            ) : (
              <div className="max-w-2xl mx-auto px-4 py-6 space-y-6">
                {messages.map((msg, i) => {
                  const isUser = msg.role === 'user'
                  const showAvatar = !isUser && (i === 0 || messages[i - 1]?.role !== 'assistant')
                  return (
                    <div key={msg.id} className={`flex gap-3 ${isUser ? 'justify-end' : ''}`}>
                      {!isUser && showAvatar && (
                        <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-sky-500 rounded-xl flex items-center justify-center shadow-sm shrink-0 mt-0.5">
                          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2.5" strokeLinecap="round">
                            <path d="M12 2L2 7l10 5 10-5-10-5z" /><path d="M2 17l10 5 10-5" /><path d="M2 12l10 5 10-5" />
                          </svg>
                        </div>
                      )}
                      {!isUser && !showAvatar && <div className="w-8 shrink-0" />}
                      <div className={`max-w-[80%] ${isUser ? 'order-1' : ''}`}>
                        <div className={`px-4 py-3 rounded-2xl text-[15px] leading-relaxed ${
                          isUser
                            ? 'bg-blue-500 text-white rounded-br-md'
                            : 'bg-white border border-neutral-200 text-neutral-800 rounded-bl-md shadow-sm'
                        }`}>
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
                    <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-sky-500 rounded-xl flex items-center justify-center shadow-sm shrink-0">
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

          {/* 底部输入区 */}
          <div className="bg-white border-t border-neutral-200 px-4 py-3 shrink-0">
            <div className="max-w-2xl mx-auto flex gap-3 items-end">
              <textarea
                ref={inputRef}
                value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={handleKeyDown}
                placeholder="描述你的设计想法... (Enter 发送，Shift+Enter 换行)"
                rows={1}
                className="flex-1 px-4 py-3 bg-neutral-50 border border-neutral-200 rounded-2xl text-[15px] placeholder:text-neutral-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 resize-none transition-all min-h-[48px] max-h-[120px]"
                onInput={(e) => {
                  const t = e.currentTarget
                  t.style.height = 'auto'
                  t.style.height = Math.min(t.scrollHeight, 120) + 'px'
                }}
              />
              <button
                onClick={handleSend}
                disabled={sending || !input.trim()}
                className="shrink-0 w-11 h-11 bg-blue-500 text-white rounded-xl flex items-center justify-center hover:bg-blue-600 disabled:opacity-30 disabled:cursor-not-allowed transition-all active:scale-95 shadow-sm shadow-blue-500/20"
              >
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <line x1="22" y1="2" x2="11" y2="13" /><polygon points="22 2 15 22 11 13 2 9 22 2" />
                </svg>
              </button>
            </div>
          </div>
        </main>

        {/* ==================== 右侧面板：轮播图 + 户型图 ==================== */}
        <aside className="hidden xl:flex w-[340px] flex-col bg-white shrink-0">
          {/* 上方：房间效果图轮播 */}
          <div className="flex-1 flex flex-col border-b border-neutral-200">
            <div className="px-4 py-3 border-b border-neutral-100 flex items-center justify-between">
              <h3 className="text-sm font-semibold text-neutral-900">
                效果图 {roomDesigns.length > 0 && `(${carouselIdx + 1}/${roomDesigns.length})`}
              </h3>
              {rooms.length > 0 && roomDesigns.length === 0 && (
                <span className="text-xs text-neutral-400">在左侧面板生成</span>
              )}
            </div>
            <div className="flex-1 flex items-center justify-center p-4 relative">
              {roomDesigns.length > 0 ? (
                <div className="w-full h-full flex flex-col">
                  {/* 轮播图 */}
                  <div className="relative flex-1 rounded-xl overflow-hidden bg-neutral-100">
                    <img
                      src={roomDesigns[carouselIdx].image_url}
                      alt={roomDesigns[carouselIdx].room_name || '效果图'}
                      className="w-full h-full object-cover"
                    />

                    {/* 左箭头 */}
                    {roomDesigns.length > 1 && (
                      <button
                        onClick={() => setCarouselIdx((i) => (i === 0 ? roomDesigns.length - 1 : i - 1))}
                        className="absolute left-2 top-1/2 -translate-y-1/2 w-8 h-8 bg-white/80 backdrop-blur rounded-full flex items-center justify-center shadow hover:bg-white transition-colors"
                      >
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="15 18 9 12 15 6" /></svg>
                      </button>
                    )}

                    {/* 右箭头 */}
                    {roomDesigns.length > 1 && (
                      <button
                        onClick={() => setCarouselIdx((i) => (i === roomDesigns.length - 1 ? 0 : i + 1))}
                        className="absolute right-2 top-1/2 -translate-y-1/2 w-8 h-8 bg-white/80 backdrop-blur rounded-full flex items-center justify-center shadow hover:bg-white transition-colors"
                      >
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
                      </button>
                    )}

                    {/* 房间名标签 */}
                    <div className="absolute bottom-2 left-2 bg-black/60 backdrop-blur text-white text-xs px-2.5 py-1 rounded-lg">
                      {roomDesigns[carouselIdx].room_name || '效果图'}
                    </div>
                  </div>

                  {/* 反馈按钮 */}
                  <div className="flex items-center justify-center gap-2 py-2">
                    <button
                      onClick={() => handleRegenerate(roomDesigns[carouselIdx].id, { liked: [roomDesigns[carouselIdx].room_name || 'room'] })}
                      className="px-3 py-1.5 text-xs bg-green-50 text-green-600 rounded-lg hover:bg-green-100 transition-colors flex items-center gap-1"
                    >
                      <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="20 6 9 17 4 12" /></svg>
                      保留
                    </button>
                    <button
                      onClick={() => {
                        const instruction = prompt('希望调整什么？（如：沙发换成布艺、墙面更暖、增加绿植）')
                        if (instruction) {
                          handleRegenerate(roomDesigns[carouselIdx].id, {
                            adjust: [{ target: roomDesigns[carouselIdx].room_name || 'room', instruction }]
                          })
                        }
                      }}
                      className="px-3 py-1.5 text-xs bg-amber-50 text-amber-600 rounded-lg hover:bg-amber-100 transition-colors"
                    >
                      调整
                    </button>
                    <button
                      onClick={() => handleRegenerate(roomDesigns[carouselIdx].id, { disliked: ['重画'] })}
                      className="px-3 py-1.5 text-xs bg-red-50 text-red-500 rounded-lg hover:bg-red-100 transition-colors"
                    >
                      重画
                    </button>
                  </div>

                  {/* 缩略图指示器 */}
                  {roomDesigns.length > 1 && (
                    <div className="flex gap-1.5 justify-center py-1">
                      {roomDesigns.map((d, i) => (
                        <button
                          key={d.id}
                          onClick={() => setCarouselIdx(i)}
                          className={`w-2 h-2 rounded-full transition-all ${
                            i === carouselIdx ? 'bg-blue-500 w-4' : 'bg-neutral-300 hover:bg-neutral-400'
                          }`}
                        />
                      ))}
                    </div>
                  )}
                </div>
              ) : (
                <div className="text-center">
                  <div className="w-16 h-16 bg-neutral-100 rounded-2xl flex items-center justify-center mx-auto mb-3">
                    <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-300">
                      <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><polyline points="21 15 16 10 5 21" />
                    </svg>
                  </div>
                  <p className="text-sm text-neutral-400">暂无效果图</p>
                  <p className="text-xs text-neutral-300 mt-1">点击左侧房间生成</p>
                </div>
              )}
            </div>
          </div>

          {/* 下方：2D 户型平面图 */}
          <div className="h-[40%] flex flex-col">
            <div className="px-4 py-3 border-b border-neutral-100">
              <h3 className="text-sm font-semibold text-neutral-900">户型平面图</h3>
            </div>
            <div className="flex-1 flex items-center justify-center p-4">
              {floorPlan?.image_url ? (
                <div className="relative w-full h-full rounded-xl overflow-hidden bg-neutral-100">
                  <img src={floorPlan.image_url} alt="户型图" className="w-full h-full object-contain" />
                </div>
              ) : (
                <div className="text-center">
                  <div className="w-16 h-16 bg-neutral-100 rounded-2xl flex items-center justify-center mx-auto mb-3">
                    <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-neutral-300">
                      <rect x="3" y="3" width="18" height="18" rx="2" /><line x1="3" y1="9" x2="21" y2="9" /><line x1="9" y1="21" x2="9" y2="9" />
                    </svg>
                  </div>
                  <p className="text-sm text-neutral-400">暂无户型图</p>
                </div>
              )}
            </div>

            {rooms.length > 0 && (
              <div className="px-4 py-2.5 border-t border-neutral-100">
                <div className="flex flex-wrap gap-1.5">
                  {rooms.map((r, i) => (
                    <span key={i} className={`text-[10px] px-2 py-1 rounded-md ${
                      hasDesign(r.name) ? 'bg-green-50 text-green-600' : 'bg-neutral-100 text-neutral-500'
                    }`}>
                      {r.name} {r.area}m²
                    </span>
                  ))}
                </div>
              </div>
            )}
          </div>
        </aside>
      </div>
    </div>
  )
}
