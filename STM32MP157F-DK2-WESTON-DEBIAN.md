# STM32MP157F-DK2 Weston configuration on Debian
* [Wayland Weston overview](https://wiki.st.com/stm32mpu/wiki/Wayland_Weston_overview)
* [How to debug Weston](https://wiki.st.com/stm32mpu/wiki/How_to_debug_Weston)
* [Running Weston](https://wayland.pages.freedesktop.org/weston/toc/running-weston.html)
* [weston.ini Ubuntu man page](https://manpages.ubuntu.com/manpages/focal/man5/weston.ini.5.html)
* [weston.ini Arch manual pages](https://man.archlinux.org/man/weston.ini.5)
* [VivanteGPUIP](https://www.verisilicon.com/en/IPPortfolio/VivanteGPUIP)

NOTE: *This guide is using some of the environment variables declared in the [STM32MP157F-DK2 Debian build on Ubuntu PC](./STM32MP157F-DK2-DEBIAN-MINIMAL-OPTEE.md)*

## Copy the GPU drivers to the SD card if not already done
```bash
sudo cp -r ${SDK_DIR}/sysroots/cortexa7t2hf-neon-vfpv4-ostl-linux-gnueabi/vendor/lib/* ${ROOTFS}/lib
```

## Copy additional resources (optional)
```bash
sudo mkdir -p ${ROOTFS}/home/debian/Pictures/
sudo cp ${WORKSPACE_DIR}/resources/logo/debian-logo-480-800.jpg ${ROOTFS}/home/debian/Pictures/
```

## Install Weston on target
```bash
sudo apt update
sudo apt install weston
```

* Create `/etc/xdg/weston/weston.ini`
```
[core]
modules=screen-share.so
shell=desktop-shell.so
#shell=kiosk-shell.so
backend=drm-backend.so
idle-time=0
repaint-window=100
require-input=false
remoting=remoting-plugin.so

[shell]
#background-image=/home/debian/Pictures/debian-logo-480-800.jpg
#background-type=scale-crop
background-color=0xff000000
clock-format=minutes
panel-color=0xff2c2c2c
panel-position=bottom
locking=false
animation=none
startup-animation=none
close-animation=none
focus-animation=none
binding-modifier=ctrl

[autolaunch]
#path=/path/to/the/application

[launcher]
icon=/usr/share/weston/icon_terminal.png
path=/usr/bin/weston-terminal

[launcher]
#icon=/path/to/the/application-icon.png
#path=/path/to/the/application
#displayname=Application Display Name

[keyboard]
keymap_layout=us

# HDMI connector
[output]
name=HDMI-A-1
mode=off
#mode=preferred

# DSI connector
[output]
name=DSI-1
#mode=off
mode=preferred
transform=rotate-90
app-ids=1000

# LTDC connector
[output]
name=DPI-1
mode=off
#mode=preferred

# LVDS connector
[output]
name=LVDS-1
mode=off
#mode=preferred

[libinput]
touchscreen_calibrator=true
calibration_helper=/bin/echo

[screen-share]
command=/usr/bin/weston --backend=rdp --shell=fullscreen --no-clients-resize
```

* Create `/etc/systemd/system/weston-graphical-session.service` for the `debian` user
```
[Unit]
Description=Weston graphical session

# Make sure we are started after logins are permitted.
Requires=systemd-user-sessions.service
After=systemd-user-sessions.service

# If you want you can make it part of the graphical session
#Before=graphical.target

# D-Bus is necessary for contacting logind. Logind is required.
Wants=dbus.socket
After=dbus.socket

[Service]
Type=notify
TimeoutStartSec=60
WatchdogSec=20
EnvironmentFile=-/etc/default/debian
Environment=XDG_SESSION_TYPE=wayland
Environment=XDG_RUNTIME_DIR=/run/user/1000
Environment=WESTON_USER=debian
Environment=WL_EGL_GBM_FENCE=0
ExecStartPre=+/usr/bin/chvt 7
ExecStart=/usr/bin/weston --modules=systemd-notify.so --log=/run/user/1000/weston.log

# The user to run the session as.
User=debian
Group=debian

# Make sure the working directory is the users home directory
WorkingDirectory=/home/debian

# Set up a full user session for the user, required by Weston.
PAMName=login

# A virtual terminal is needed.
TTYPath=/dev/tty7
TTYReset=yes
TTYVHangup=yes
TTYVTDisallocate=yes

# Fail to start if not controlling the tty.
StandardInput=tty-fail

# Defaults to journal.
StandardOutput=journal
StandardError=journal

# Log this user with utmp, letting it show up with commands 'w' and 'who'.
UtmpIdentifier=tty7
UtmpMode=user

[Install]
Alias=display-manager.service
WantedBy=multi-user.target
```

* Reload unit files after creating or editing the service
```bash
sudo systemctl daemon-reload
```

## Start Weston session process (root user)
```bash
sudo XDG_RUNTIME_DIR=/run weston
```

## Weston session as a systemd service (debian user)
```bash
# Start/Stop the weston graphical session
sudo systemctl start weston-graphical-session.service
sudo systemctl status weston-graphical-session.service
sudo systemctl stop weston-graphical-session.service
# Enable the weston graphical session at system startup
sudo systemctl enable weston-graphical-session.service
```

## Weston service logs
```bash
sudo journalctl -b -u weston-graphical-session.service --no-pager
sudo tail -n 100 /run/user/1000/weston.log
```
