import api from './api'
import type { Conversation, Message, NeedAnalysis } from '@/types'

export const createConversation = (floorPlanId: number) =>
  api.post<{ data: Conversation }>('/conversations', { floor_plan_id: floorPlanId })

export const getConversation = (id: number) =>
  api.get<{ data: Conversation & { messages: Message[] } }>(`/conversations/${id}`)

export const sendMessage = (conversationId: number, content: string, images?: string[]) =>
  api.post<{ data: Message }>(`/conversations/${conversationId}/messages`, {
    content,
    images: images || [],
  })

export const getAnalysis = (conversationId: number) =>
  api.post<{ data: NeedAnalysis }>(`/conversations/${conversationId}/analysis`)
