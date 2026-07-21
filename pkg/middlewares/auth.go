package middlewares

import (
	"context"
	"errors"
	"strings"
	"time"

	"lab3/pkg/global"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// ============================================================
// JWT 认证中间件
// 负责生成、解析 Token，以及 Hertz 请求拦截校验
// ============================================================

var (
	// JwtSecret JWT 签名密钥，通过 InitJwt() 在应用启动时注入
	JwtSecret []byte
	// TokenExpiry Token 默认过期时长
	TokenExpiry = 24 * time.Hour

	ErrTokenMissing = errors.New("缺少认证令牌")
	ErrTokenInvalid = errors.New("令牌无效或已过期")
)

// Claims 自定义 JWT 载荷，嵌入标准 RegisteredClaims 并扩展业务字段
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// InitJwt 初始化 JWT 密钥（应在 config.InitConfig 之后调用）
func InitJwt(secret string) {
	JwtSecret = []byte(secret)
}

// GenerateToken 根据用户信息签发 JWT Token
func GenerateToken(userID uint, username string) (string, error) {
	tokenID := uuid.New().String()
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "lab3-memo",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtSecret)
}

// ParseToken 解析并校验 Token 字符串，成功返回 Claims
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		// 防御性地校验签名算法
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("非法的签名算法")
		}
		return JwtSecret, nil
	})
	if err != nil {
		return nil, ErrTokenInvalid
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, ErrTokenInvalid
}

// ExtractBearerToken 统一解析 Authorization: Bearer <token> 请求头。
func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", ErrTokenMissing
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New("Authorization 头格式错误，应为: Bearer <token>")
	}

	return strings.TrimSpace(parts[1]), nil
}

// JwtAuth 返回一个 Hertz HandlerFunc，作为 JWT 认证中间件
// 从请求头 Authorization: Bearer <token> 中提取并校验 Token，
// 校验通过后将 user_id / username 注入请求上下文
func JwtAuth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// ---------- 1. 提取 Authorization 头 ----------
		tokenString, err := ExtractBearerToken(string(c.Request.Header.Peek("Authorization")))
		if err != nil {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, map[string]interface{}{
				"code":    401,
				"message": err.Error(),
			})
			return
		}

		// ---------- 2. 校验 Token 有效性 ----------
		claims, err := ParseToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, map[string]interface{}{
				"code":    401,
				"message": err.Error(),
			})
			return
		}

		blacklistKey := "blacklist:" + claims.ID
		isBlacklisted, err := global.RedisClient.Exists(blacklistKey).Result()
		if err != nil {
			c.AbortWithStatusJSON(consts.StatusInternalServerError, map[string]interface{}{
				"code":    500,
				"message": "黑名单检查失败",
			})
			return
		}
		if isBlacklisted == 1 {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, map[string]interface{}{
				"code":    401,
				"message": "令牌已失效",
			})
			return
		}
		// ---------- 3. 将用户信息写入上下文 ----------
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		// ---------- 4. 放行 ----------
		c.Next(ctx)
	}
}
