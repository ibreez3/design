import { create } from 'zustand'
import type { FloorPlan, Conversation, Message, Design } from '@/types'

interface DesignState {
  floorPlan: FloorPlan | null
  conversation: Conversation | null
  messages: Message[]
  designs: Design[]
  currentStep: number

  setFloorPlan: (fp: FloorPlan) => void
  setConversation: (conv: Conversation) => void
  setMessages: (msgs: Message[]) => void
  addMessage: (msg: Message) => void
  setDesigns: (designs: Design[]) => void
  addDesign: (design: Design) => void
  setStep: (step: number) => void
  reset: () => void
}

export const useDesignStore = create<DesignState>((set) => ({
  floorPlan: null,
  conversation: null,
  messages: [],
  designs: [],
  currentStep: 0,

  setFloorPlan: (fp) => set({ floorPlan: fp, currentStep: 1 }),
  setConversation: (conv) => set({ conversation: conv, currentStep: 2 }),
  setMessages: (msgs) => set({ messages: msgs }),
  addMessage: (msg) => set((s) => ({ messages: [...s.messages, msg] })),
  setDesigns: (designs) => set({ designs }),
  addDesign: (design) => set((s) => ({ designs: [...s.designs, design], currentStep: 4 })),
  setStep: (step) => set({ currentStep: step }),
  reset: () => set({ floorPlan: null, conversation: null, messages: [], designs: [], currentStep: 0 }),
}))
