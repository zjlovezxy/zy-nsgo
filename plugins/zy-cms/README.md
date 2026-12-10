# ZyCMS 影视插件（MyDouyin 插件包）

将 `zy-nsgo` 的 Apple CMS（T1 XML / T2 JSON）视频采集与多线路解析能力打包为 [MyDouyin](https://github.com/margbug01/MyDouyin) 兼容插件（基于 `moejs` TypeScript 运行时）。

## 安装到 MyDouyin

```sh
# 1. 从本地目录安装
mydouyin plugin install ./plugins/zy-cms

# 2. 校验插件清单与生命周期
mydouyin plugin verify zycms --probe
```

## 添加与使用片源

出于合规考虑，插件不内置任何第三方采集站地址。安装后：
1. 在 MyDouyin 中切换到 **「ZyCMS 影视」**（归属「影视剧集」分组，`⌘4` / `Ctrl+4`）。
2. 在搜索框输入 `addsite:https://你的采集站/api.php/provide/vod` 即可保存该站点并立即加载片库。
3. 支持添加多个站点，搜索时自动跨站聚合，播放页自动解析多线路并支持切线与连续选集播放。
