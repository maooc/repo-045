FROM postgres:15-bookworm

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --fix-missing \
    wget \
    git \
    sudo \
    && rm -rf /var/lib/apt/lists/*

ENV GO_VERSION=1.22.0
ENV GO_DOWNLOAD_URL=https://golang.org/dl/go${GO_VERSION}.linux-amd64.tar.gz
ENV GOROOT=/usr/local/go
ENV GOPATH=/go
ENV PATH=$GOROOT/bin:$GOPATH/bin:$PATH

RUN wget -q $GO_DOWNLOAD_URL -O /tmp/go${GO_VERSION}.linux-amd64.tar.gz \
    && rm -rf $GOROOT \
    && tar -C /usr/local -xzf /tmp/go${GO_VERSION}.linux-amd64.tar.gz \
    && rm /tmp/go${GO_VERSION}.linux-amd64.tar.gz \
    && mkdir -p $GOPATH/src $GOPATH/bin $GOPATH/pkg \
    && go version

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main .

RUN chmod +x startup.sh

RUN git config --global user.name "Docker Build" \
    && git config --global user.email "docker@example.com" \
    && git init \
    && git add -A \
    && git commit -m "Initial commit"

EXPOSE 8080

CMD ["/app/startup.sh"]
