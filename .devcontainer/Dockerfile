FROM golang:1.24

RUN apt-get update && apt-get install -y \
    git \
    curl \
    vim \
    tmux \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/go-delve/delve/cmd/dlv@latest

WORKDIR /workspace