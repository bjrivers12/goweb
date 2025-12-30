FROM golang:1.23

# Install common tools
RUN apt-get update && apt-get install -y \
    git \
    curl \
    vim \
    tmux \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace
