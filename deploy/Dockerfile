FROM node:24-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY resources/ resources/
COPY tsconfig.json vite.config.ts ./
ARG VITE_REVERB_APP_KEY
RUN test -n "$VITE_REVERB_APP_KEY" && npm run build

FROM golang:1.27.5-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY bootstrap/ bootstrap/
COPY commands/ commands/
COPY database/ database/
COPY events/ events/
COPY handlers/ handlers/
COPY jobs/ jobs/
COPY listeners/ listeners/
COPY models/ models/
COPY resources/views/ resources/views/
COPY resources/resources.go resources/
COPY routes/ routes/
COPY services/ services/
RUN CGO_ENABLED=0 go build -trimpath -o /out/jilcord .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && addgroup -S -g 10001 jilcord && adduser -S -D -H -u 10001 -G jilcord jilcord
WORKDIR /app
COPY --from=server /out/jilcord /usr/local/bin/jilcord
COPY --from=assets /src/public/build/ public/build/
COPY public/favicon.ico public/
RUN mkdir -p storage && chown jilcord:jilcord storage
USER jilcord
EXPOSE 8000
ENTRYPOINT ["jilcord"]
