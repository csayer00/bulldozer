OUT := fs
RFS := $(OUT)/rootfs
INITRD := $(OUT)/initrd.img
GO_ENV    := CGO_ENABLED=0 GOOS=linux GOARCH=amd64
GO_FLAGS  := -trimpath -ldflags="-s -w -extldflags '-static'"
