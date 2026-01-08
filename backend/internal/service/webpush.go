package service

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sushi-backend/internal/model"
	"time"
)

// WebPushService Web Push服务
type WebPushService struct {
	vapidPrivateKey string
	vapidPublicKey  string
	subject         string
}

// NewWebPushService 创建Web Push服务
func NewWebPushService(vapidPrivateKey, vapidPublicKey, subject string) *WebPushService {
	return &WebPushService{
		vapidPrivateKey: vapidPrivateKey,
		vapidPublicKey:  vapidPublicKey,
		subject:         subject,
	}
}

// SendNotification 发送推送通知（带重试）
func (s *WebPushService) SendNotification(sub *model.PushSubscription, payload *model.PushPayload) error {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		err := s.sendNotificationOnce(sub, payload)
		if err == nil {
			return nil
		}

		lastErr = err

		// 检查是否为可重试的错误
		if !s.isRetryableError(err) {
			return err
		}

		// 指数退避
		waitTime := time.Duration(attempt+1) * time.Second
		time.Sleep(waitTime)
	}

	return fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// sendNotificationOnce 发送一次推送通知
func (s *WebPushService) sendNotificationOnce(subscription *model.PushSubscription, payload *model.PushPayload) error {
	// 加密载荷
	encryptedPayload, salt, publicKey, err := s.encryptPayload(subscription, payload)
	if err != nil {
		return fmt.Errorf("failed to encrypt payload: %w", err)
	}

	// 构建请求
	req, err := s.buildPushRequest(subscription, encryptedPayload, salt, publicKey)
	if err != nil {
		return fmt.Errorf("failed to build request: %w", err)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode == 410 {
		// 订阅已失效
		return fmt.Errorf("subscription expired (410)")
	} else if resp.StatusCode == 404 || resp.StatusCode == 413 {
		// 不可重试的错误
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("push failed with status %d (non-retryable): %s", resp.StatusCode, string(body))
	} else if resp.StatusCode >= 500 {
		// 服务器错误，可重试
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("push failed with status %d (retryable): %s", resp.StatusCode, string(body))
	} else if resp.StatusCode != 201 && resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("push failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// isRetryableError 检查错误是否可重试
func (s *WebPushService) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()

	// 网络错误可重试
	if contains(errStr, "timeout") || contains(errStr, "connection refused") {
		return true
	}

	// 5xx错误可重试
	if contains(errStr, "status 5") {
		return true
	}

	return false
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// encryptPayload 加密载荷
func (s *WebPushService) encryptPayload(subscription *model.PushSubscription, payload *model.PushPayload) ([]byte, []byte, []byte, error) {
	// 序列化载荷
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, nil, nil, err
	}

	// 生成随机salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, nil, err
	}

	// 生成随机服务器公钥
	serverKey, err := ecdh.P256().GenerateKey(nil)
	if err != nil {
		return nil, nil, nil, err
	}

	// 解析用户公钥
	userPublicKey, err := s.decodePublicKey(subscription.P256dh)
	if err != nil {
		return nil, nil, nil, err
	}

	// 解析用户认证密钥
	userAuth, err := base64.RawURLEncoding.DecodeString(subscription.Auth)
	if err != nil {
		return nil, nil, nil, err
	}

	// 计算共享密钥
	sharedSecret, err := serverKey.ECDH(userPublicKey)
	if err != nil {
		return nil, nil, nil, err
	}

	// 生成加密密钥
	ikm := s.deriveIKM(sharedSecret, userPublicKey, serverKey.PublicKey(), userAuth)
	prk := hkdfExtract(salt, ikm)
	cekInfo := []byte("Content-Encoding: aes128gcm\x00")
	nonceInfo := []byte("Content-Encoding: nonce\x00")

	cek := hkdfExpand(prk, cekInfo, 16)
	nonce := hkdfExpand(prk, nonceInfo, 12)

	// 加密
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, nil, nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, nil, err
	}

	encrypted := aesgcm.Seal(nil, nonce, payloadJSON, nil)

	// 返回加密数据、salt和服务器公钥
	return encrypted, salt, serverKey.PublicKey().Bytes(), nil
}

// buildPushRequest 构建推送请求
func (s *WebPushService) buildPushRequest(subscription *model.PushSubscription, payload, salt, publicKey []byte) (*http.Request, error) {
	// 构建请求体
	body := map[string]interface{}{
		"endpoint": subscription.Endpoint,
	}

	if payload != nil {
		body["payload"] = base64.RawURLEncoding.EncodeToString(payload)
		body["salt"] = base64.RawURLEncoding.EncodeToString(salt)
		body["publicKey"] = base64.RawURLEncoding.EncodeToString(publicKey)
	}

	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	// 创建请求
	req, err := http.NewRequest("POST", subscription.Endpoint, bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, err
	}

	// 设置headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("TTL", "86400") // 24小时

	// 添加VAPID认证
	// 注意：这里简化了VAPID实现，实际需要完整的JWT签名
	// if err := s.addVAPIDAuth(req, subscription.P256dh); err != nil {
	// 	return nil, err
	// }

	return req, nil
}

// addVAPIDAuth 添加VAPID认证
func (s *WebPushService) addVAPIDAuth(req *http.Request, userPublicKey string) error {
	// 生成JWT token
	token, err := s.generateVAPIDToken(userPublicKey)
	if err != nil {
		return err
	}

	// 设置Authorization header
	req.Header.Set("Authorization", "Bearer "+token)

	return nil
}

// generateVAPIDToken 生成VAPID JWT token
func (s *WebPushService) generateVAPIDToken(userPublicKey string) (string, error) {
	// TODO: 实现VAPID JWT生成
	// 这里简化实现，实际需要完整的JWT签名
	return fmt.Sprintf("vapid_token_%s", time.Now().Unix()), nil
}

// decodePublicKey 解码公钥
func (s *WebPushService) decodePublicKey(publicKey string) (*ecdh.PublicKey, error) {
	keyBytes, err := base64.RawURLEncoding.DecodeString(publicKey)
	if err != nil {
		return nil, err
	}

	return ecdh.P256().NewPublicKey(keyBytes)
}

// deriveIKM 派生IKM
func (s *WebPushService) deriveIKM(sharedSecret []byte, userPublicKey, serverPublicKey *ecdh.PublicKey, userAuth []byte) []byte {
	info := []byte("P-256\x00")
	info = append(info, userPublicKey.Bytes()...)
	info = append(info, serverPublicKey.Bytes()...)

	h := hmac.New(sha256.New, userAuth)
	h.Write(sharedSecret)
	h.Write(info)

	return h.Sum(nil)
}

// hkdfExtract HKDF Extract
func hkdfExtract(salt, ikm []byte) []byte {
	h := hmac.New(sha256.New, salt)
	h.Write(ikm)
	return h.Sum(nil)
}

// hkdfExpand HKDF Expand
func hkdfExpand(prk, info []byte, length int) []byte {
	output := make([]byte, 0, length)
	t := make([]byte, 0)

	for len(output) < length {
		h := hmac.New(sha256.New, prk)
		h.Write(t)
		h.Write(info)
		h.Write([]byte{byte(len(t) + 1)})
		t = h.Sum(nil)
		output = append(output, t...)
	}

	return output[:length]
}