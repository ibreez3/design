import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { sendCode, login } from '@/services/auth'
import { useAuthStore } from '@/store/auth'

export default function Login() {
  const [phone, setPhone] = useState('')
  const [code, setCode] = useState('')
  const [step, setStep] = useState<'phone' | 'code'>('phone')
  const [loading, setLoading] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const setAuth = useAuthStore((s) => s.setAuth)
  const navigate = useNavigate()

  const handleSendCode = async () => {
    if (!phone || phone.length !== 11 || countdown > 0) return
    setLoading(true)
    try {
      await sendCode(phone)
      setStep('code')
      setCountdown(60)
      const timer = setInterval(() => {
        setCountdown((n) => {
          if (n <= 1) { clearInterval(timer); return 0 }
          return n - 1
        })
      }, 1000)
    } catch {
      alert('发送验证码失败')
    } finally {
      setLoading(false)
    }
  }

  const handleLogin = async () => {
    if (!code || code.length < 4) return
    setLoading(true)
    try {
      const res: any = await login(phone, code)
      setAuth(res.token, res.user)
      navigate('/upload')
    } catch {
      alert('登录失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 via-white to-sky-50 relative overflow-hidden">
      {/* 抽象几何装饰 */}
      <div className="absolute inset-0 pointer-events-none">
        <div className="absolute top-20 left-10 w-72 h-72 bg-blue-200/20 rounded-full blur-3xl" />
        <div className="absolute bottom-20 right-10 w-96 h-96 bg-sky-200/20 rounded-full blur-3xl" />
        <div className="absolute top-1/3 right-1/4 w-48 h-48 bg-indigo-100/20 rounded-full blur-2xl" />

        {/* 几何线条 */}
        <svg className="absolute inset-0 w-full h-full opacity-[0.04]" viewBox="0 0 1200 800">
          <line x1="0" y1="200" x2="400" y2="0" stroke="#3b82f6" strokeWidth="1" />
          <line x1="200" y1="800" x2="600" y2="0" stroke="#3b82f6" strokeWidth="1" />
          <line x1="800" y1="800" x2="1200" y2="400" stroke="#3b82f6" strokeWidth="1" />
          <line x1="600" y1="0" x2="1000" y2="800" stroke="#0ea5e9" strokeWidth="1" />
          <circle cx="900" cy="200" r="150" fill="none" stroke="#3b82f6" strokeWidth="1" />
          <circle cx="300" cy="600" r="100" fill="none" stroke="#0ea5e9" strokeWidth="1" />
          <rect x="800" y="500" width="80" height="80" fill="none" stroke="#3b82f6" strokeWidth="1" rx="4" />
        </svg>
      </div>

      {/* 登录卡片 */}
      <div className="relative z-10 w-full max-w-[400px] mx-4">
        <div className="bg-white/80 backdrop-blur-xl rounded-2xl shadow-xl shadow-blue-900/5 p-8 sm:p-10">

          {/* Logo + 标题 */}
          <div className="text-center mb-8">
            <div className="w-12 h-12 bg-gradient-to-br from-blue-500 to-sky-500 rounded-xl flex items-center justify-center shadow-lg shadow-blue-500/20 mx-auto mb-4">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <rect x="3" y="3" width="18" height="18" rx="2" />
                <line x1="3" y1="9" x2="21" y2="9" />
                <line x1="9" y1="21" x2="9" y2="9" />
              </svg>
            </div>
            <h1 className="text-xl font-bold text-neutral-900 tracking-tight">空间设计工作室</h1>
            <p className="text-sm text-neutral-400 mt-1.5">登录您的账户以继续</p>
          </div>

          {/* 表单 */}
          {step === 'phone' ? (
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-neutral-600 mb-1.5">手机号</label>
                <input
                  type="tel"
                  placeholder="请输入手机号"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value.replace(/\D/g, ''))}
                  maxLength={11}
                  className="w-full px-4 py-3 bg-neutral-50 border border-neutral-200 rounded-xl text-[15px] placeholder:text-neutral-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 transition-all"
                />
              </div>
              <button
                onClick={handleSendCode}
                disabled={loading || phone.length !== 11}
                className="w-full py-3 bg-blue-500 text-white rounded-xl text-[15px] font-medium hover:bg-blue-600 disabled:opacity-40 disabled:cursor-not-allowed transition-all active:scale-[0.98] shadow-sm shadow-blue-500/20"
              >
                {loading ? '发送中...' : '获取验证码'}
              </button>
            </div>
          ) : (
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-neutral-600 mb-1.5">验证码</label>
                <input
                  type="text"
                  inputMode="numeric"
                  placeholder="请输入 6 位验证码"
                  value={code}
                  onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))}
                  maxLength={6}
                  autoFocus
                  className="w-full px-4 py-3 bg-neutral-50 border border-neutral-200 rounded-xl text-[15px] text-center tracking-[0.3em] placeholder:text-neutral-400 placeholder:tracking-normal focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 transition-all"
                />
                <p className="text-xs text-neutral-400 mt-2 text-center">
                  验证码已发送至 {phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')}
                </p>
              </div>
              <button
                onClick={handleLogin}
                disabled={loading || code.length < 4}
                className="w-full py-3 bg-blue-500 text-white rounded-xl text-[15px] font-medium hover:bg-blue-600 disabled:opacity-40 disabled:cursor-not-allowed transition-all active:scale-[0.98] shadow-sm shadow-blue-500/20"
              >
                {loading ? '登录中...' : '登录'}
              </button>
              <div className="flex items-center justify-between text-sm">
                <button
                  onClick={() => { setStep('phone'); setCode('') }}
                  className="text-neutral-400 hover:text-neutral-600 transition-colors"
                >
                  更换手机号
                </button>
                <button
                  onClick={handleSendCode}
                  disabled={countdown > 0}
                  className="text-blue-500 hover:text-blue-600 disabled:text-neutral-300 transition-colors font-medium"
                >
                  {countdown > 0 ? `${countdown}s 后重发` : '重新发送'}
                </button>
              </div>
            </div>
          )}

          {/* 底部 */}
          <div className="mt-8 pt-6 border-t border-neutral-100 text-center space-y-3">
            <p className="text-xs text-neutral-400">
              未注册手机号将自动创建账户
            </p>
            <p className="text-xs text-neutral-300">
              &copy; 2026 空间设计工作室
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}
