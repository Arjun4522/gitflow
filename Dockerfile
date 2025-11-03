FROM golang:1.21-bullseye

# Install dependencies
RUN apt-get update && apt-get install -y \
    libpcap-dev \
    pkg-config \
    iproute2 \
    net-tools \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 go build -o gf ./cmd/gf

# Command to run the application
CMD ["./gf", "--help"]