package cronjob

import (
	"sync"
)

// HandlerRegistry Handler 注册表
type HandlerRegistry interface {
	// Register 注册 Handler
	Register(handler JobHandler)
	// Get 根据任务类型获取 Handler
	Get(jobType string) (JobHandler, bool)
	// All 获取所有已注册的 Handler
	All() []JobHandler
}

// defaultRegistry 默认注册表实现
type defaultRegistry struct {
	mu       sync.RWMutex
	handlers map[string]JobHandler
}

// NewHandlerRegistry 创建新的注册表
func NewHandlerRegistry() HandlerRegistry {
	return &defaultRegistry{
		handlers: make(map[string]JobHandler),
	}
}

// Register 注册 Handler
func (r *defaultRegistry) Register(handler JobHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[handler.Type()] = handler
}

// Get 根据任务类型获取 Handler
func (r *defaultRegistry) Get(jobType string) (JobHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	handler, exists := r.handlers[jobType]
	return handler, exists
}

// All 获取所有已注册的 Handler
func (r *defaultRegistry) All() []JobHandler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handlers := make([]JobHandler, 0, len(r.handlers))
	for _, handler := range r.handlers {
		handlers = append(handlers, handler)
	}
	return handlers
}

// DefaultRegistry 默认全局注册表
var DefaultRegistry = NewHandlerRegistry()
