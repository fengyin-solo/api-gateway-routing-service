Bug 是 ListRoutes 直接返回内部对象，调用方修改列表元素会污染存储。触发：创建路由→读取列表→改 Path→再次读取详情。错误信息：stored route was mutated through list result。
