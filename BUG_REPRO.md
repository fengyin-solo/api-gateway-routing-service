Bug 是 ListPlugins 暴露内部指针。触发：创建插件→列表改名称→再次读取。错误信息：plugin mutated。
