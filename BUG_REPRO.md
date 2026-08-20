Bug 是单条 Get 接口返回共享对象。触发：读取四类对象并修改→再次读取。错误信息：route leaked/upstream leaked/credential leaked/plugin leaked。
