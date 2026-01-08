import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

interface CartItem {
  productId: number
  name: string
  price: number
  quantity: number
  imageUrl: string
}

type SyncStatus = 'synced' | 'syncing' | 'conflict' | 'offline'

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])
  const syncStatus = ref<SyncStatus>('synced')
  const lastSyncTime = ref<number>(0)
  const isOffline = ref(!navigator.onLine)

  const totalItems = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0))

  const totalPrice = computed(() => items.value.reduce((sum, item) => sum + item.price * item.quantity, 0))
  const subtotal = computed(() => totalPrice.value)
  const deliveryFee = computed(() => (totalPrice.value > 0 && totalPrice.value < 50 ? 5.0 : 0))
  const total = computed(() => subtotal.value + deliveryFee.value)

  function init() {
    const saved = localStorage.getItem('cart')
    if (saved) {
      try {
        items.value = JSON.parse(saved)
      } catch {
        localStorage.removeItem('cart')
      }
    }

    // Load sync status
    const savedSyncStatus = localStorage.getItem('cart-sync-status')
    if (savedSyncStatus) {
      syncStatus.value = savedSyncStatus as SyncStatus
    }

    // Load last sync time
    const savedSyncTime = localStorage.getItem('cart-last-sync')
    if (savedSyncTime) {
      lastSyncTime.value = parseInt(savedSyncTime, 10)
    }

    // Listen for online/offline events
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
  }

  function save() {
    localStorage.setItem('cart', JSON.stringify(items.value))
    localStorage.setItem('cart-sync-status', syncStatus.value)
    localStorage.setItem('cart-last-sync', lastSyncTime.value.toString())
  }

  function handleOnline() {
    isOffline.value = false
    // Auto sync when online
    syncToServer()
  }

  function handleOffline() {
    isOffline.value = true
    syncStatus.value = 'offline'
    save()
  }

  async function syncToServer() {
    if (isOffline.value) {
      return
    }

    syncStatus.value = 'syncing'

    try {
      // Try to sync with server
      // This is a simplified implementation
      // In a real app, you would have a backend endpoint to sync cart
      const token = localStorage.getItem('token')
      if (!token) {
        // No user logged in, cart is already in localStorage
        syncStatus.value = 'synced'
        lastSyncTime.value = Date.now()
        save()
        return
      }

      // Here you would call your API to sync cart
      // const response = await api.post('/cart/sync', { items: items.value })

      // For now, just mark as synced
      syncStatus.value = 'synced'
      lastSyncTime.value = Date.now()
      save()
    } catch (error) {
      console.error('Failed to sync cart:', error)
      syncStatus.value = 'offline'
      save()
    }
  }

  function addItem(item: Omit<CartItem, 'quantity'>, quantity: number = 1) {
    const existing = items.value.find(i => i.productId === item.productId)
    if (existing) {
      existing.quantity += quantity
    } else {
      items.value.push({ ...item, quantity })
    }
    syncStatus.value = isOffline.value ? 'offline' : 'synced'
    save()
  }

  function updateQuantity(productId: number, quantity: number) {
    const item = items.value.find(i => i.productId === productId)
    if (item) {
      if (quantity <= 0) {
        removeItem(productId)
      } else {
        item.quantity = Math.min(quantity, 99)
        syncStatus.value = isOffline.value ? 'offline' : 'synced'
        save()
      }
    }
  }

  function removeItem(productId: number) {
    items.value = items.value.filter(i => i.productId !== productId)
    syncStatus.value = isOffline.value ? 'offline' : 'synced'
    save()
  }

  function clear() {
    items.value = []
    syncStatus.value = 'synced'
    save()
  }

  // 合并游客购物车到用户购物车
  function mergeFromTemp(tempItems: CartItem[]) {
    for (const tempItem of tempItems) {
      const existing = items.value.find(i => i.productId === tempItem.productId)
      if (existing) {
        existing.quantity += tempItem.quantity
      } else {
        items.value.push(tempItem)
      }
    }
    syncStatus.value = 'synced'
    save()
  }

  // 处理冲突（服务器版本优先）
  async function resolveConflict(serverItems: CartItem[]) {
    // Server wins - replace local cart with server cart
    items.value = serverItems
    syncStatus.value = 'synced'
    lastSyncTime.value = Date.now()
    save()
  }

  // 恢复离线数据（本地版本优先）
  function restoreOfflineData() {
    // Local wins - keep current items
    syncStatus.value = 'synced'
    lastSyncTime.value = Date.now()
    save()
  }

  init()

  return {
    items,
    totalItems,
    totalPrice,
    subtotal,
    deliveryFee,
    total,
    syncStatus,
    lastSyncTime,
    isOffline,
    addItem,
    updateQuantity,
    removeItem,
    clear,
    mergeFromTemp,
    syncToServer,
    resolveConflict,
    restoreOfflineData,
    init
  }
})
