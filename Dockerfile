FROM golang:alpine as builder
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.tuna.tsinghua.edu.cn/g' /etc/apk/repositories && \
    apk add --update --no-cache bash
ENV GO111MODULE=on
ENV CGO_ENABLED=1
WORKDIR /go/src/go_backend_scratch
RUN go env -w GOPROXY=https://goproxy.cn,direct
COPY ./ ./
RUN go env && go list && go build -v -a -ldflags "-extldflags \"-static\" " -o server .

FROM alpine:latest
LABEL MAINTAINER="fengjianjian007@gmail.com"

WORKDIR /go/src/go_backend_scratch

COPY --from=builder /go/src/go_backend_scratch/server ./
COPY --from=builder /go/src/go_backend_scratch/config.yaml ./
COPY --from=builder /go/src/go_backend_scratch/resource ./resource

EXPOSE 8080

CMD ["./server"]