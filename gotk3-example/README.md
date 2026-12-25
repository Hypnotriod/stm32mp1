# gotk3-example
* [Create a simple hello-world application](https://wiki.st.com/stm32mpu/wiki/Getting_started/STM32MP1_boards/STM32MP135x-DK/Develop_on_Arm%C2%AE_Cortex%C2%AE-A7/Create_a_simple_hello-world_application)
* [gotk3](https://github.com/gotk3/gotk3)
* [GTK CSS properties](https://docs.gtk.org/gtk3/css-properties.html)

Go `GTK3` build for stm32mp1 `armv7hf` in `Docker` container example.

## Build locally (Ubuntu/Debian)
```bash
sudo apt install -y build-essential libgtk-3-dev libgtk-4-dev libgirepository1.0-dev
make build APPLICATION=hello-world
```

## Build for the target platform inside the Docker container
Build the Docker image:
```bash
make build-armv7hf-docker-image
```
Build the gotk3 `hello-world` example (initial build may take about half an hour):
```bash
make build-armv7hf GO_TAGS=no_x11 APPLICATION=hello-world
# Windows:
# make build-armv7hf GO_TAGS=no_x11 APPLICATION=hello-world CURDIR=%cd%
```
Artifacts:
* gotk3-example/bin/hello-world-armv7hf

Build the `webview` example:
```bash
make build-armv7hf GO_TAGS=gtk3_webkit2gtk_4_1 APPLICATION=webview
# Windows:
# make build-armv7hf GO_TAGS=gtk3_webkit2gtk_4_1 APPLICATION=webview CURDIR=%cd%
```
Artifacts:
* gotk3-example/bin/webview-armv7hf

## Run the application on the target device from Weston
* Transfer the `gotk3-example/bin/hello-world-armv7hf` application file to the `/home/debian/Programs/` folder on the target board.
* Transfer the `resources/go-icon-24x24.png` icon file to the `/home/debian/Programs/` folder on the target board.
* Make the application executable with `sudo chmod +x hello-world-armv7hf`
* Update the `/etc/xdg/weston/weston.ini` with the following:
```txt
[launcher]
icon=/home/debian/Programs/go-icon-24x24.png
path=/home/debian/Programs/hello-world-armv7hf
```
* Restart `weston-graphical-session.service` with:
```bash
sudo systemctl restart weston-graphical-session.service
```
* A `blue gopher` icon should appear in the bottom left corner of the screen to launch the application.
