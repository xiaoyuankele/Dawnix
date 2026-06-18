package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	authService "github.com/hobbyGG/Dawnix/internal/auth/service"
	"go.uber.org/zap"
)

type Handler struct {
	svc    *authService.Service
	logger *zap.Logger
}

func NewHandler(svc *authService.Service, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) Register(rg *gin.RouterGroup) {
	r := rg.Group("auth")
	r.POST("signup", h.Signup)
	r.POST("signin", h.Signin)
	r.POST("logout", h.Logout)
	r.GET("me/permissions", h.GetPermissions) //新增权限管理接口2026.5.3 这个接口已经弃用了5.10
}

type RegisterReq struct {
	Username    string `json:"username" binding:"required"`  //这里的结构体字段和json标签是为了接收前端传来的数据
	Password    string `json:"password" binding:"required"`
	DisplayName string `json:"display_name"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 注册
func (h *Handler) Signup(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, h.logger, "failed to bind signup request", err)
		return
	}

	result, err := h.svc.Register(c.Request.Context(), &authService.RegisterParams{
		Username:    req.Username,
		Password:    req.Password,
		DisplayName: req.DisplayName,
	})
	if err != nil {
		if errors.Is(err, authService.ErrUsernameAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		writeInternalError(c, h.logger, "signup failed", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// 登录
func (h *Handler) Signin(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, h.logger, "failed to bind signin request", err)
		return
	}

	result, err := h.svc.Login(c.Request.Context(), &authService.LoginParams{Username: req.Username, Password: req.Password})
	if err != nil {
		if errors.Is(err, authService.ErrInvalidCredentials) {
			writeUnauthorizedError(c, authService.ErrInvalidCredentials.Error())
			return
		}
		writeInternalError(c, h.logger, "signin failed", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Logout(c *gin.Context) {
	// JWT is stateless in current implementation, so logout is a client-side token discard.
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// 新增权限管理接口2026.5.3
func (h *Handler) GetPermissions(c *gin.Context) {
	uid, ok := c.Get("uid") //从上下文中获取用户ID，用户ID是在
	if !ok {
		writeUnauthorizedError(c, "missing uid") //判断用户是否有认证
		return
	}
	userID, ok := uid.(string)
	if !ok || userID == "" {
		writeUnauthorizedError(c, "invalid uid") //判断用户ID是否为空
		return
	} 
	//对前端的合法性进行检验完

	//进入下一层service层，执行下一层的逻辑
	perms, err := h.svc.ListUserPermissions(c.Request.Context(), userID)
	if err != nil {
		writeInternalError(c, h.logger, "list user permissions failed", err)
		return
	}

	//返回用户的权限列表给前端，前端根据权限码来控制界面元素的显示和接口的访问
	c.JSON(http.StatusOK, gin.H{
		"data": perms,
	})
	// uid, _ := c.Get("uid")
	// userID, _ := uid.(string)
	// perms, err := h.svc.ListUserPermissions(c.Request.Context(),userID)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{
	// 		"error": err.Error(),
	// 	})
	// }
	// c.JSON(http.StatusOK,gin.H{
	// 	"data": perms,
	// })
}

//1.用户登录接口执行的先后顺序？先后顺序如何决定？
//2.检查代码书写的合法性，不合法要进行彻底地解耦，方便维护！ 查清楚目前方案地技术架构！
