/**
 * Push Notification Service
 * Manages push notification subscription, permission requests, and event handling
 */

import { isMobileOrTablet } from '@/utils/device'

// Types
export interface PushSubscription {
  endpoint: string
  keys: {
    p256dh: string
    auth: string
  }
}

export interface PermissionStatus {
  default: boolean
  granted: boolean
  denied: boolean
}

class PushNotificationService {
  private subscription: PushSubscription | null = null
  private permission: NotificationPermission = 'default'
  private isSupported: boolean = false

  constructor() {
    this.checkSupport()
  }

  /**
   * Check if push notifications are supported
   */
  private checkSupport(): void {
    this.isSupported =
      'serviceWorker' in navigator &&
      'PushManager' in window &&
      'Notification' in window &&
      isMobileOrTablet()

    if (this.isSupported) {
      this.permission = Notification.permission
    }
  }

  /**
   * Check if push notifications are supported
   */
  isPushSupported(): boolean {
    return this.isSupported
  }

  /**
   * Get current permission status
   */
  getPermissionStatus(): PermissionStatus {
    return {
      default: this.permission === 'default',
      granted: this.permission === 'granted',
      denied: this.permission === 'denied'
    }
  }

  /**
   * Request notification permission
   */
  async requestPermission(): Promise<NotificationPermission> {
    if (!this.isSupported) {
      console.warn('Push notifications not supported')
      return 'denied'
    }

    if (this.permission === 'granted') {
      return this.permission
    }

    try {
      const result = await Notification.requestPermission()
      this.permission = result
      return result
    } catch (error) {
      console.error('Error requesting notification permission:', error)
      return 'denied'
    }
  }

  /**
   * Subscribe to push notifications
   */
  async subscribe(): Promise<PushSubscription | null> {
    if (!this.isSupported) {
      console.warn('Push notifications not supported')
      return null
    }

    if (this.permission !== 'granted') {
      console.warn('Notification permission not granted')
      return null
    }

    try {
      // Get Service Worker registration
      const registration = await navigator.serviceWorker.ready

      // Subscribe to push
      const pushSubscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: this.urlBase64ToUint8Array(
          import.meta.env.VITE_VAPID_PUBLIC_KEY || ''
        ) as BufferSource
      })

      if (!pushSubscription) {
        console.error('Push subscription failed')
        return null
      }

      // Convert to our format
      this.subscription = {
        endpoint: pushSubscription.endpoint,
        keys: {
          p256dh: this.arrayBufferToBase64(pushSubscription.getKey('p256dh')!),
          auth: this.arrayBufferToBase64(pushSubscription.getKey('auth')!)
        }
      }

      // Send subscription to backend
      await this.sendSubscriptionToBackend(this.subscription)

      return this.subscription
    } catch (error) {
      console.error('Error subscribing to push notifications:', error)
      return null
    }
  }

  /**
   * Unsubscribe from push notifications
   */
  async unsubscribe(): Promise<boolean> {
    if (!this.subscription) {
      return false
    }

    try {
      const registration = await navigator.serviceWorker.ready
      const pushSubscription = await registration.pushManager.getSubscription()

      if (pushSubscription) {
        await pushSubscription.unsubscribe()
      }

      // Remove from backend
      await this.removeSubscriptionFromBackend(this.subscription)

      this.subscription = null
      return true
    } catch (error) {
      console.error('Error unsubscribing from push notifications:', error)
      return false
    }
  }

  /**
   * Send subscription to backend
   */
  private async sendSubscriptionToBackend(
    subscription: PushSubscription
  ): Promise<void> {
    try {
      const response = await fetch('/api/push/subscribe', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify(subscription)
      })

      if (!response.ok) {
        throw new Error('Failed to send subscription to backend')
      }
    } catch (error) {
      console.error('Error sending subscription to backend:', error)
      throw error
    }
  }

  /**
   * Remove subscription from backend
   */
  private async removeSubscriptionFromBackend(
    subscription: PushSubscription
  ): Promise<void> {
    try {
      const response = await fetch('/api/push/unsubscribe', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify({ endpoint: subscription.endpoint })
      })

      if (!response.ok) {
        throw new Error('Failed to remove subscription from backend')
      }
    } catch (error) {
      console.error('Error removing subscription from backend:', error)
      throw error
    }
  }

  /**
   * Listen for push events
   */
  setupPushListeners(): void {
    if (!this.isSupported) {
      return
    }

    // Listen for push events in Service Worker
    navigator.serviceWorker.addEventListener('message', (event) => {
      if (event.data.type === 'PUSH_RECEIVED') {
        console.log('Push received:', event.data.payload)
        // Handle push notification
        this.handlePushNotification(event.data.payload)
      }
    })

    // Listen for notification clicks
    navigator.serviceWorker.addEventListener('message', (event) => {
      if (event.data.type === 'NOTIFICATION_CLICKED') {
        console.log('Notification clicked:', event.data.payload)
        // Handle notification click
        this.handleNotificationClick(event.data.payload)
      }
    })
  }

  /**
   * Handle incoming push notification
   */
  private handlePushNotification(payload: any): void {
    // Dispatch event for components to handle
    window.dispatchEvent(
      new CustomEvent('push-received', {
        detail: payload
      })
    )
  }

  /**
   * Handle notification click
   */
  private handleNotificationClick(payload: any): void {
    // Navigate to appropriate page based on notification type
    if (payload.data?.url) {
      window.location.href = payload.data.url
    }

    // Dispatch event for components to handle
    window.dispatchEvent(
      new CustomEvent('notification-clicked', {
        detail: payload
      })
    )
  }

  /**
   * Convert URL-safe base64 to Uint8Array
   */
  private urlBase64ToUint8Array(base64String: string): Uint8Array {
    const padding = '='.repeat((4 - (base64String.length % 4)) % 4)
    const base64 = (base64String + padding)
      .replace(/-/g, '+')
      .replace(/_/g, '/')

    const rawData = window.atob(base64)
    const outputArray = new Uint8Array(rawData.length)

    for (let i = 0; i < rawData.length; ++i) {
      outputArray[i] = rawData.charCodeAt(i)
    }

    return outputArray
  }

  /**
   * Convert ArrayBuffer to base64
   */
  private arrayBufferToBase64(buffer: ArrayBuffer): string {
    let binary = ''
    const bytes = new Uint8Array(buffer)
    const len = bytes.byteLength

    for (let i = 0; i < len; i++) {
      binary += String.fromCharCode(bytes[i]!)
    }

    return window.btoa(binary)
  }

  /**
   * Get current subscription
   */
  getSubscription(): PushSubscription | null {
    return this.subscription
  }
}

// Export singleton instance
export const pushService = new PushNotificationService()

export default pushService