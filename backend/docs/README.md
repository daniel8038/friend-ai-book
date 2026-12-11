# docs（Swagger 生成目录）

本目录只放 `swag init` 生成的文件，**请勿手改**：

- `docs.go`
- `swagger.json`
- `swagger.yaml`

学习笔记、Swagger 使用说明见上级目录：[`../sdocs/`](../sdocs/)，其中接口文档流程见 [`../sdocs/swagger使用.md`](../sdocs/swagger使用.md)。

重新生成：

```bash
cd book/backend && make swag
```
