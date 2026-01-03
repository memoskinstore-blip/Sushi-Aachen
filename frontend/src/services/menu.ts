import api from './api'

// ============= Type Definitions =============

export interface MenuItem {
  id: number
  name: Record<string, string>
  description: Record<string, string>
  original_price: number
  seckill_price?: number
  stock_status: string
  image_url: string
}

export interface MenuResponse {
  code: number
  message: string
  data: MenuItem[]
}

export interface ProductDetail extends MenuItem {
  stock: number
  images: string[]
  activity_type?: string
  activity_end_time?: string
}

export interface ProductResponse {
  code: number
  message: string
  data: ProductDetail
}

// ============= API Service =============

export const menuApi = {
  /**
   * 获取菜单列表
   * @returns Promise<MenuResponse>
   */
  async getMenu(): Promise<MenuResponse> {
    const response = await api.get<MenuResponse>('/api/menu')
    return response.data
  },

  /**
   * 获取商品详情
   * @param id - 商品ID
   * @returns Promise<ProductResponse>
   */
  async getProduct(id: number): Promise<ProductResponse> {
    const response = await api.get<ProductResponse>(`/api/product/${id}`)
    return response.data
  }
}

export default menuApi
