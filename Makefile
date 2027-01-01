# output dir
OUT := fs

# rootfs build dir and final initrd output
RFS := $(OUT)/rootfs
INITRD := $(OUT)/initrd.img

# go compiler settings so it compiles for linux and is self-contained/doesnt need anything except the kernel
ENV    := CGO_ENABLED=0 GOOS=linux GOARCH=amd64
FLAGS  := -trimpath -ldflags="-s -w -extldflags '-static'"

OSEDIRS := $(wildcard ose/*)
CSEDIRS := $(wildcard cse/*)
EXECBINS := $(patsubst ose/%,$(RFS)/bin/%,$(OSEDIRS)) \
			$(patsubst cse/%,$(RFS)/sysbin/%,$(CSEDIRS))

# telling what it can make
.PHONY: all initrd clean 
all: $(INITRD)

# compiles main.go in a specific way so it doesnt need anything except the kernel itself. main.go is init
$(RFS)/init: main.go go.mod
	@mkdir -p $(RFS)
	$(ENV) go build $(FLAGS) -o $@ .
	chmod +x $@

# compile the commands from ose/ into the rootfs/bin/
$(RFS)/bin/%: ose/%/main.go go.mod
	@mkdir -p $(RFS)/bin
	$(ENV) go build $(FLAGS) -o $@ ./$<
	chmod +x $@

# compile the commands from cse/ into the rootfs/sysbin/
$(RFS)/sysbin/%: cse/%/main.go go.mod
	@mkdir -p $(RFS)/sysbin
	$(ENV) go build $(FLAGS) -o $@ ./$<
	chmod +x $@

# packs everything and creates initrd with required folders.
$(INITRD): $(RFS)/init $(EXECBINS)
	@mkdir -p $(RFS)/dev $(RFS)/proc $(RFS)/sys $(RFS)/tmp 
	cd $(RFS) && find . -print0 | cpio --null -ov --format=newc 2>/dev/null | gzip -9 > ../initrd.img
	@echo "RAM image done. $(INITRD) ($$(du -h $(INITRD) | cut -f1))"

# cleans up
clean:
	rm -rf $(OUT)