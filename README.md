# OFM Common

Shared generic Go contracts and infrastructure; library, not service or business-domain package.

## Ownership and flow

Protobuf/gRPC contracts; shared zap logging, Prometheus metrics, OpenTelemetry and Kafka/NATS helpers.

## Technologies and libraries

Go, Buf/protobuf, gRPC, zap, Prometheus client_golang, OTel SDK/OTLP, kafka-go, NATS.

| Library | Role |
|---|---|
| `go.uber.org/zap` / `ofm-common/pkg/logging` | Structured JSON application logs. |
| `google.golang.org/grpc` + protobuf | Typed internal RPC APIs and generated wire contracts. |
| `segmentio/kafka-go` | Kafka consumer/producer integration for event, CDC, or recovery flows. |
| `nats.go` | NATS connection and JetStream command/event transport. |
| `prometheus/client_golang` / shared metrics | Counters, histograms and `/metrics` exposition. |
| OpenTelemetry SDK + OTLP | Distributed trace creation/export; HTTP/gRPC instrumentation where the service has those boundaries. |

## Configuration

| Setting | Details |
|---|---|
| Runtime environment | No runtime env; consumers configure shared packages. |


## Tests and validation

No runtime env; consumers configure shared packages.

## Development

```sh
go test ./...
go build ./...
```

Shared contracts are regenerated from schemas, not edited in generated output. Documentation outputs should be regenerated from canonical contracts.

## Related references

- Shared contracts: [ofm-common](https://github.com/ofm-microservices/ofm-common)
- Local infrastructure: [ofm-infra](https://github.com/ofm-microservices/ofm-infra)
