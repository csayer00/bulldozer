#!/bin/bash
echo "Please check you are in the project root before continuing. Waiting 1.5 seconds"
sleep 1.5
echo "Launching QEMU"
qemu-system-x86_64 \
    -kernel /boot/vmlinuz-$(shell uname -r) \
    -initrd fs/initrd.img \
    -m 512M \
    -append "console=ttyS0" \
    -nographic