# Etapa de build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copie os arquivos de dependências (assumindo que go.mod e go.sum estão na raiz)
COPY go.mod go.sum ./
RUN go mod download

# Copie o restante do código fonte
COPY . .

# Compile a aplicação; ajuste o caminho se necessário
RUN CGO_ENABLED=0 GOOS=linux go build -o whodo-api-categories ./cmd/myapp

# Etapa final: imagem mínima para rodar o app
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/whodo-api-categories .

EXPOSE 8040

CMD ["./whodo-api-categories"]