# bulldozer
Minimal linux distro + go implementation of some utilities. Included kernel [here](/kernel/vmlinuz-7.3.9-x86_64) is a Fedora Core 45 kernel 7.3.9 from my Bazzite installation.

> [!WARNING]
> Currently the Go runtime will fail if you crun a command such as `ls` or `cd` without any extra parameters. This happened because i was trying to allow more parameters. I'll fix it soon

## Building
Root permissions required to build
### Build requirements
| Package  | Commands | Note |
| -------- | -------- | ---- |
| golang    | go     |      |
| make    | make     |      |
| cpio    | cpio     |      |
| gzip    | gzip     |      |
| findutils    | find     |      |
| qemu-utils    | qemu-img, qemu-nbd     | qemu-img on Arch, you also need to install qemu-system-x86_64 if you are using qemu.sh |
| parted    | parted     |      |
| e2fsprogs    | mkfs.ext4     |      |
| sudo    | sudo     |   Makefile is coded to use sudo to run commands as root   |

### Building
Use make and it will build all Go files in ose/[appname]/, cse/appname/, build the stage 1 init and pack it into the initrd, create the rootfs qcow2 with compiled bins from /ose/ in /bin/ and /cse/ /sbin/, and put the initrd.img in fs/ aswell as the RootWritableFS.qcow2. Also in fs/ is the file sctucture before packing. initfs/ is empty because it only holds `init` which is stage 1 of init and then it mounts and bootstraps the ext4 fs on RootWritableFS.qcow2 to get to a shell. If you plan to edit the qemu.sh or the root mounting portion of stage1 init (./main.go) make sure te device names are matching. Additional files you wanna add to the rootfs can go in rootfs_include

## Making apps

> [!NOTE]
> Important system binaries like shutdown and reboot should go in cse/

There is no TTY, so be careful with complicated apps.
Create a folder with your apps name in ose/ and the folder name will be the executable name. Create a main.go file in said folder and move any needed libraries or other things into the same folder. For example:
```bash
mkdir ose/snake/
touch main.go
# Of course, replace the input dir with the location of your Go library
cp ~/projects/snake/lib/libsnakeengine.go /ose/snake/

make all
ls fs/rootfs/bin
# Here, it should show all other apps + yours with the name being the folder name

# QEMU
chmod +x ./qmeu.sh
./qemu.sh
```
In QEMU after kernel logs (pid after bdsh start may vary):
```
(bdi stage 1 and 2 debug msgs)
bdsh in /> snake
```

## Running in QEMU
First, make sure qemu-system-x86_64 is installed. Then, add permissions to qemu.sh and run it.
```
chmod +x ./qemu.sh && ./qemu.sh
```