OUT := fs
INITFS := $(OUT)/initfs
INITRD := $(OUT)/initrd.img
ROOTFS := $(OUT)/rootfs
ROOTFS_INCLUDE := rootfs_include
QC2 := $(OUT)/RootWritableFS.qcow2

# go compiler settings so it compiles for linux and is self-contained/doesnt need anything except the kernel
ENV    := CGO_ENABLED=0 GOOS=linux GOARCH=amd64
FLAGS  := -trimpath -ldflags="-s -w -extldflags '-static'"
OSEDIRS := $(wildcard ose/*)
CSEDIRS := $(wildcard cse/*)
EXECBINS := $(patsubst ose/%,$(ROOTFS)/bin/%,$(OSEDIRS)) \
			$(patsubst cse/%,$(ROOTFS)/sbin/%,$(CSEDIRS))

# telling what it can make
.PHONY: all initrd clean rootfs
all: $(INITRD) $(QC2)

# init compiling
$(INITFS)/init: main.go go.mod
	@mkdir -p $(INITFS) $(ROOTFS)
	$(ENV) go build $(FLAGS) -o $@ .
	chmod +x $@

# compile the commands from ose/ into the rootfs/bin/
$(ROOTFS)/bin/%: ose/%/main.go go.mod
	@mkdir -p $(ROOTFS)/bin
	$(ENV) go build $(FLAGS) -o $@ ./$<
	chmod +x $@

# compile the commands from cse/ into the rootfs/sbin/
$(ROOTFS)/sbin/%: cse/%/main.go go.mod
	@mkdir -p $(ROOTFS)/sbin
	$(ENV) go build $(FLAGS) -o $@ ./$<
	chmod +x $@

# packs everything and creates initrd with required folders.
$(INITRD): $(INITFS)/init $(EXECBINS)
	@mkdir -p $(INITFS)/dev $(INITFS)/proc $(INITFS)/sys $(INITFS)/tmp $(INITFS)/mnt 
	cd $(INITFS) && find . -print0 | cpio --null -ov --format=newc 2>/dev/null | gzip -9 > ../initrd.img
	@echo "RAM image done. $(INITRD) ($$(du -h $(INITRD) | cut -f1))"

$(QC2): $(EXECBINS)
	@mkdir -p $(ROOTFS)/dev $(ROOTFS)/proc $(ROOTFS)/sys $(ROOTFS)/tmp $(ROOTFS)/mnt /tmp/bd_makerootfs
	qemu-img create -f qcow2 $(QC2) 2G
	sudo modprobe nbd max_part=8
	sudo qemu-nbd --connect=/dev/nbd0 $(QC2)
	sudo parted -s /dev/nbd0 mklabel gpt
	sudo parted -s /dev/nbd0 mkpart primary ext4 1MiB 100%
	sudo mkfs.ext4 /dev/nbd0p1
	sudo mount /dev/nbd0p1 /tmp/bd_makerootfs
	sudo cp -a $(ROOTFS)/. /tmp/bd_makerootfs/
	sudo cp -a $(ROOTFS_INCLUDE)/. /tmp/bd_makerootfs/
	sudo umount /tmp/bd_makerootfs
	sudo qemu-nbd --disconnect /dev/nbd0
	@echo "rootfs image done. $(QC2) ($$(du -h $(QC2) | cut -f1))"

# cleans up
clean:
	rm -rf $(OUT)