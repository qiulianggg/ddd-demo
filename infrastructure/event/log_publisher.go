// Package event 提供领域事件发布实现
package event

import (
	"context"
	"fmt"

	"github.com/jasonqqiu/ddd-demo/domain/order"
)

// LogEventPublisher 日志事件发布器（开发/测试用）
type LogEventPublisher struct{}

// NewLogEventPublisher 创建日志事件发布器
func NewLogEventPublisher() *LogEventPublisher {
	return &LogEventPublisher{}
}

// Publish 发布领域事件（此处仅打印，生产环境可替换为 MQ 实现）
func (p *LogEventPublisher) Publish(_ context.Context, events []order.DomainEvent) error {
	for _, e := range events {
		fmt.Printf("[EVENT] %s at %s\n", e.EventName(), e.OccurredTime().Format("2006-01-02 15:04:05"))
	}
	return nil
}
