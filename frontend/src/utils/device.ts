/**
 * Device Detection Utility
 * Detects if the user is on a mobile device or tablet for PWA feature targeting
 */

/**
 * Check if the device is a mobile device or tablet
 * Uses both viewport width and User-Agent detection for accuracy
 *
 * @returns {boolean} true if device is mobile or tablet, false for desktop
 */
export const isMobileOrTablet = (): boolean => {
  // Method 1: Viewport width detection (standard mobile breakpoint)
  const isMobileViewport = window.matchMedia('(max-width: 768px)').matches;

  // Method 2: User-Agent detection
  const isMobileUA = /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(
    navigator.userAgent
  );

  // Return true if either method indicates mobile/tablet
  return isMobileViewport || isMobileUA;
};

/**
 * Check if the device is specifically a tablet (iPad or Android tablet)
 *
 * @returns {boolean} true if device is a tablet
 */
export const isTablet = (): boolean => {
  const userAgent = navigator.userAgent;
  return /iPad|Android(?!.*Mobile)/i.test(userAgent);
};

/**
 * Check if the device is specifically a mobile phone (not tablet)
 *
 * @returns {boolean} true if device is a mobile phone
 */
export const isMobilePhone = (): boolean => {
  const userAgent = navigator.userAgent;
  return /Android.*Mobile|iPhone|iPod|BlackBerry|IEMobile|Opera Mini/i.test(userAgent);
};

/**
 * Check if the device is iOS (iPhone or iPad)
 *
 * @returns {boolean} true if device is iOS
 */
export const isIOS = (): boolean => {
  return /iPad|iPhone|iPod/.test(navigator.userAgent);
};

/**
 * Check if the device is Android
 *
 * @returns {boolean} true if device is Android
 */
export const isAndroid = (): boolean => {
  return /Android/i.test(navigator.userAgent);
};

/**
 * Get device type for analytics or logging
 *
 * @returns {string} Device type: 'desktop', 'mobile', 'tablet'
 */
export const getDeviceType = (): string => {
  if (isTablet()) {
    return 'tablet';
  }
  if (isMobileOrTablet()) {
    return 'mobile';
  }
  return 'desktop';
};

/**
 * Check if PWA is supported on the current device
 *
 * @returns {boolean} true if PWA features are supported
 */
export const isPWASupported = (): boolean => {
  // PWA is supported on modern browsers on mobile/tablet
  // Desktop browsers also support PWA but we choose not to show install prompts
  return 'serviceWorker' in navigator && 'PushManager' in window;
};

/**
 * Check if the app is running in standalone mode (installed PWA)
 *
 * @returns {boolean} true if app is running in standalone mode
 */
export const isStandaloneMode = (): boolean => {
  return (
    (window.matchMedia('(display-mode: standalone)').matches) ||
    (window.navigator as any).standalone === true
  );
};

/**
 * Listen for viewport changes and notify when device type changes
 * Useful for responsive design adjustments
 *
 * @param callback - Function to call when device type changes
 * @returns {function} Cleanup function to remove the listener
 */
export const onDeviceTypeChange = (callback: (deviceType: string) => void): (() => void) => {
  const mediaQuery = window.matchMedia('(max-width: 768px)');

  const handler = (e: MediaQueryListEvent) => {
    const newDeviceType = e.matches ? 'mobile' : 'desktop';
    callback(newDeviceType);
  };

  // Modern browsers
  if (mediaQuery.addEventListener) {
    mediaQuery.addEventListener('change', handler);
    return () => mediaQuery.removeEventListener('change', handler);
  }
  // Older browsers
  else if (mediaQuery.addListener) {
    mediaQuery.addListener(handler);
    return () => mediaQuery.removeListener(handler);
  }

  return () => {};
};

export default {
  isMobileOrTablet,
  isTablet,
  isMobilePhone,
  isIOS,
  isAndroid,
  getDeviceType,
  isPWASupported,
  isStandaloneMode,
  onDeviceTypeChange,
};