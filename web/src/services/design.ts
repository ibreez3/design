import api from './api'
import type { Design, DesignFeedback, Designer } from '@/types'

// 生图接口超时 120 秒（Wanx 通常 30-60 秒）
const genApi = api

export const generateDesign = (conversationId: number, type: 'preview' | 'detailed', roomName?: string) =>
  genApi.post<{ data: Design }>('/designs/generate', {
    conversation_id: conversationId,
    type,
    room_name: roomName,
  }, { timeout: 120000 })

export const regenerateDesign = (designId: number, feedback: string | DesignFeedback) =>
  genApi.post<{ data: Design }>(`/designs/${designId}/regenerate`, {
    feedback: typeof feedback === 'string' ? feedback : JSON.stringify(feedback),
  }, { timeout: 120000 })

export const getDesign = (id: number) =>
  api.get<{ data: Design }>(`/designs/${id}`)

export const listDesigns = (floorPlanId: number) =>
  api.get<{ data: Design[] }>('/designs', { params: { floor_plan_id: floorPlanId } })

export const listDesigners = () =>
  api.get<{ data: Designer[] }>('/designers')

export const getDesigner = (id: number) =>
  api.get<{ data: Designer }>(`/designers/${id}`)

export const generateReport = (conversationId: number) =>
  api.post<{ data: { report_url: string } }>(`/reports/${conversationId}`)
