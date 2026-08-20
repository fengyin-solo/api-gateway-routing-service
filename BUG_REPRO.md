Bug 是 ListCredentials 暴露内部指针。触发：创建凭证→列表改名称→再次读取。错误信息：credential mutated。
