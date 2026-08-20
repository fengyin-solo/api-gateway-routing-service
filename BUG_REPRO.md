Bug 是策略列表接口返回共享对象。触发：读取四类策略列表并修改→再次读取。错误信息：rate limit leaked/log leaked/health leaked/breaker leaked。
