import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

interface CartItem {
  productId: number
  name: string
  price: number
  quantity: number
  imageUrl: string
}

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])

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
  }

  function save() {
    localStorage.setItem('cart', JSON.stringify(items.value))
  }

  function addItem(item: Omit<CartItem, 'quantity'>, quantity: number = 1) {
    const existing = items.value.find(i => i.productId === item.productId)
    if (existing) {
      existing.quantity += quantity
    } else {
      items.value.push({ ...item, quantity })
    }
    save()
  }

  function updateQuantity(productId: number, quantity: number) {
    const item = items.value.find(i => i.productId === productId)
    if (item) {
      if (quantity <= 0) {
        removeItem(productId)
      } else {
        item.quantity = Math.min(quantity, 99)
        save()
      }
    }
  }

  function removeItem(productId: number) {
    items.value = items.value.filter(i => i.productId !== productId)
    save()
  }

  function clear() {
    items.value = []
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
    addItem,
    updateQuantity,
    removeItem,
    clear,
    mergeFromTemp,
    init
  }
})
