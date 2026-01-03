import api from './api'

export interface CreateGroupBuyRequest {
    product_id: number
    target_quantity: number
    price: number
    duration_minutes: number
}

export interface JoinGroupBuyRequest {
    product_id: number
    quantity: number
    payment_method: string
}

export interface GroupBuyDetail {
    id: number
    share_code: string
    product_name: string
    product_name_en?: string
    product_image?: string
    original_price: number
    group_price: number
    required_participants: number
    current_participants: number
    initiator_name: string
    initiator_avatar?: string
    status: string
    expires_at: string
    created_at: string
    participants?: Participant[]
}

export interface Participant {
    user_id: number
    name: string
    avatar?: string
    joined_at: string
}

export interface GroupBuyItem {
    id: number
    share_code: string
    product_name: string
    product_image?: string
    group_price: number
    required_participants: number
    current_participants: number
    progress: number
    status: string
    expires_at: string
}

export interface GroupBuyStats {
    total_groups: number
    active_groups: number
    completed_groups: number
    total_participants: number
}

export const groupBuyService = {
    create(data: CreateGroupBuyRequest) {
        return api.post('/api/group/create', data)
    },

    join(code: string, data: JoinGroupBuyRequest) {
        return api.post(`/api/group/join/${code}`, data)
    },

    get(code: string) {
        return api.get(`/api/group/${code}`)
    },

    getMy() {
        return api.get('/api/group/my')
    },

    getStats() {
        return api.get('/api/group/stats')
    }
}
