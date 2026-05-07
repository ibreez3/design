import api from './api'

export const sendCode = (phone: string) =>
  api.post('/auth/send-code', { phone })

export const login = (phone: string, code: string) =>
  api.post('/auth/login', { phone, code })
