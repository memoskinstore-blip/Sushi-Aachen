import axios from 'axios'

// 使用相对路径，让Vite代理生效
// 开发环境：/api → http://localhost:8080 (通过Vite proxy)
// 生产环境：需要配置VITE_API_BASE_URL环境变量
const baseURL = import.meta.env.VITE_API_BASE_URL || ''

const api = axios.create({
    baseURL: baseURL,
    timeout: 10000,
    headers: {
        'Content-Type': 'application/json'
    }
})

// 请求拦截器：自动添加 Token
api.interceptors.request.use(config => {
    const token = localStorage.getItem('token') || localStorage.getItem('admin_token')
    if (token) {
        config.headers.Authorization = `Bearer ${token}`
    }
    return config
}, error => {
    return Promise.reject(error)
})

// 响应拦截器：统一处理错误
api.interceptors.response.use(
    response => response,
    error => {
        // CORS错误特征
        if (error.message === 'Network Error' && !error.response) {
            console.error('[API] CORS或网络错误:', {
                url: error.config?.url,
                method: error.config?.method,
                baseURL: error.config?.baseURL,
                fullURL: `${error.config?.baseURL || ''}${error.config?.url || ''}`
            })
            error.message = '网络连接失败，请检查网络设置或联系管理员'
        }

        // HTTP错误
        if (error.response) {
            const status = error.response.status
            const data = error.response.data

            switch (status) {
                case 401:
                    error.message = '未授权，请重新登录'
                    // 清除token
                    localStorage.removeItem('token')
                    localStorage.removeItem('admin_token')
                    localStorage.removeItem('user')
                    break
                case 403:
                    error.message = '没有权限访问此资源'
                    break
                case 404:
                    error.message = '请求的资源不存在'
                    break
                case 500:
                    error.message = '服务器错误，请稍后重试'
                    break
                default:
                    error.message = data?.message || `请求失败 (${status})`
            }
        }

        return Promise.reject(error)
    }
)

export default api
