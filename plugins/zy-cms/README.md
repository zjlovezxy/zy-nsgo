# ZyCMS 影视插件（MyDouyin 插件包）

将 `zy-nsgo` 的 Apple CMS（T1 XML / T2 JSON）视频采集与多线路解析能力打包为 [MyDouyin](https://github.com/margbug01/MyDouyin) 兼容插件（基于 `moejs` TypeScript 运行时）。

## 安装到 MyDouyin

```sh
# 1. 从本地目录安装
mydouyin plugin install ./plugins/zy-cms

# 2. 校验插件清单与生命周期
mydouyin plugin verify zycms --probe
```

## 添加与一键批量导入片源

出于合规考虑，插件不内置任何第三方采集站地址。安装后在 MyDouyin 中按 `⌘4` / `Ctrl+4` 切到 **「ZyCMS 影视」**，在搜索框直接输入以下任意格式即可一键导入并保存：

1. **单个站点**：`addsite:https://你的采集站/api.php/provide/vod`（或直接粘贴完整采集 API URL）。
2. **远程订阅一键同步**：`sub:https://你的订阅地址/sites.json`（或直接粘贴 `.json` 订阅直链）。
3. **批量粘贴站点 JSON**：直接粘贴站点 JSON（兼容 `zy-nsgo` 导出数组 `[{"name","api"}]`、`{"sites":[...]}`、`{"api_site":{...}}`）。
4. **批量粘贴多个 URL**：用空格、逗号或换行分隔多个采集站 API 地址。
5. **片源管理命令**：输入 `listsites` 查看已导入站点，输入 `clearsites` 清空全部片源。
