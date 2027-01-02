#!/bin/bash
echo "Please check you are in the project root before continuing. Waiting 1.5 seconds"
sleep 1.5
echo "Launching QEMU"

qemu-system-x86_64 \
    -kernel /boot/ostree/default-720a2676eee955028608ffc6804dae65c4e82b85a81f4c79c317dde4bc3c89fe/vmlinuz-7.3.9-ogc1.1.fc45.x86_64 \
    -initrd fs/initrd.img \
    -m 512M \
    -hda RootWritableFS.qcow2
    # -append "console=ttyS0" \
    # -nographic