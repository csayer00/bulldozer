# bulldozer
Kinda a Linux distro written in go. I say 'kinda' because **literally everything is executed from init**. Init is a shell.

## Building
Use make and it will build all Go files in ose/[appname]/main.go. The Makefile already ensures that everything will go in the right place and named the correct thing, so everything isnt ```main``` in /bin on the rootfs

## Making apps

> [!IMPORTANT]
> If you want your app in this repo and not in another repo or in a fork of this, it currently needs to print the PID and executable location.

> [!NOTE]
> Important system binaries like shutdown and reboot should go in cse/

There is no TTY, so be careful with complicated apps.
Create a folder with your apps name in ose/ and the folder name will be the executable name. Create a main.go file in said folder and move any needed libraries or other things into the same folder. For example:
```bash
mkdir ose/snake/
touch main.go
# Of course, replace the input dir with the location of your Go library
cp ~/projects/snake/lib/libsnakeengine.go /ose/snake

make all
ls fs/rootfs/bin
# Here, it should show all other apps + yours with the name being the folder name

# QEMU
chmod +x ./qmeu.sh
./qemu.sh
```
In QEMU after kernel logs (pid after bdsh start may vary):
```
Welcome to bulldozer init
Proccess:  1
Starting bdsh
Proccess:  126
bdsh> snake
```

## Running in QEMU
First, make sure qemu-system-x86_64 is installed. Then, add permissions to qemu.sh and run it.
```
chmod +x ./qemu.sh && ./qemu.sh
```