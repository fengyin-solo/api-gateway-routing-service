Bug 是 ListCircuitBreakers 暴露内部指针。触发：创建熔断器→列表改阈值→再次读取。错误信息：circuit breaker mutated。
