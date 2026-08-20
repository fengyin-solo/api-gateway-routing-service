Bug 是 ListUpstreams 暴露内部指针。触发：创建上游→读取列表→改 Target→再次读取详情。错误信息：upstream mutated。
