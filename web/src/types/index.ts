export interface User {
  id: number
  phone: string
  nickname: string
  avatar: string
  role: 'customer' | 'designer' | 'admin'
}

export interface FloorPlan {
  id: number
  user_id: number
  image_url: string
  original_filename: string
  parse_status: 'pending' | 'parsed' | 'failed'
  parsed_data: ParsedData | null
  created_at: string
}

export interface ParsedData {
  rooms: RoomInfo[]
  total_area: number
  floors: number
  type: string
}

export interface RoomInfo {
  name: string
  area: number
  shape: string
  position: string
}

export interface Conversation {
  id: number
  user_id: number
  floor_plan_id: number
  status: 'active' | 'completed'
  ai_analysis: NeedAnalysis | null
  created_at: string
  updated_at: string
}

export interface Message {
  id: number
  conversation_id: number
  role: 'user' | 'assistant' | 'system'
  content: string
  images: string[]
  action?: string
  created_at: string
}

export interface NeedAnalysis {
  style: string
  colors: string[]
  budget: string
  household_info: string
  special_needs: string[]
  summary: string
}

export interface Design {
  id: number
  user_id: number
  conversation_id: number
  floor_plan_id: number
  type: 'preview' | 'detailed'
  room_name?: string
  image_url: string
  has_watermark: boolean
  status: 'generating' | 'completed' | 'failed'
  redo_count: number
  feedback?: string
  prompt?: string
  negative_prompt?: string
  seed?: number
  parent_id?: number
  feedback_struct?: DesignFeedback
  created_at: string
}

export interface DesignFeedback {
  keep?: string[]
  adjust?: Array<{ target: string; instruction: string }>
  avoid?: string[]
  instruction?: string
}

export interface Designer {
  id: number
  user_id: number
  name: string
  bio: string
  portfolio: string[]
  phone: string
  wechat: string
  status: string
}

export interface ApiResponse<T> {
  data: T
  error?: string
}
