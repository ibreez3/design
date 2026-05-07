import api from './api'
import type { FloorPlan } from '@/types'

export const uploadFloorPlan = (file: File) => {
  const formData = new FormData()
  formData.append('file', file)
  return api.post<{ data: FloorPlan }>('/floor-plans', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export const getFloorPlan = (id: number) =>
  api.get<{ data: FloorPlan }>(`/floor-plans/${id}`)
