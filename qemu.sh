#!/bin/bash
echo "Please check you are in the project root before continuing. Waiting 1.5 seconds"
sleep 1.5
echo "Launching QEMU"

qemu-system-x86_64 \
    -kernel kernel/vmlinuz-7.3.9-x86_64 \
    -initrd fs/initrd.img \
    -m 512M \
    -hda fs/RootWritableFS.qcow2 \
    -vga none \
    -device VGA,edid=on,xres=1920,yres=1080 \
    -append "console=tty0 video=1920x1080"