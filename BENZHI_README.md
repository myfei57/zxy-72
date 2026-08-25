基于 Go 实现的海水淡化反渗透与膜冲洗控制平台项目，一款后端服务，完成取水、预处理、高压泵升压、膜组产水、浓水排放、产水储存、停机冲洗与运行审计。

## 运行

```sh
go build -mod=vendor ./...
./desalplant
```

默认监听 `127.0.0.1:8080`，可用 `DESALPLANT_ADDR` 和 `DESALPLANT_DATA` 调整地址与数据目录。

## 接口

- `GET /health`
- `GET /api/status`
- `POST /api/start`
- `POST /api/shutdown`
- `POST /api/switch`
- `POST /api/maintain`
- `GET /api/telemetry`
- `GET /api/report`
- `GET /api/audit`
- `GET /api/summary`
- `GET /api/selftest`
