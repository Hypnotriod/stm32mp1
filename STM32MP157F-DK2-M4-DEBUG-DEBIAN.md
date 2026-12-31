# STM32MP157F-DK2 M4 core debug in Production Mode with STM32CubeIDE on Debian 
* [Linux remoteproc framework overview](https://wiki.st.com/stm32mpu/wiki/Linux_remoteproc_framework_overview)
* [Cortex-M remote processor management overview](https://wiki.st.com/stm32mpu/wiki/Cortex-M_remote_processor_management_overview)
* [Remote debugging using gdbserver](https://wiki.st.com/stm32mpu/wiki/GDB#Remote_debugging_using_gdbserver)
* [Modify, rebuild and reload a firmware](https://wiki.st.com/stm32mpu/wiki/Getting_started/STM32MP1_boards/STM32MP157x-DK2/Develop_on_Arm%C2%AE_Cortex%C2%AE-M4/Modify,_rebuild_and_reload_a_firmware)
* [How to setup target password in STM32CubeIDE](https://wiki.stmicroelectronics.cn/stm32mpu/wiki/How_to_setup_target_password_in_STM32CubeIDE)
* [Error executing event gdb-attach on target](https://forum.digikey.com/t/debian-on-stm32mp157-debug-cm4-core-in-stm32cubeide/15533)

## Configure the target board:
* Install the `gdbserver`
```bash
sudo apt install gdbserver
```
* Set a password for the `root` user:
```bash
sudo su
passwd
```
* Update the `/etc/ssh/sshd_config` with:
```txt
PermitRootLogin yes
```

## Generate a "blink" project in the `STM32CubeMX`:
* Choose the `STM32MP157F-DK2` board at the `Board Selector`
* `Initialize all the peripherals with default mode` -> `Yes`
* Search for the `PH7` or `LED_Y` in `Pinout View`
* Left click on the highlighted pin -> verify if `GPIO_Output` is set
* Right click on the highlighted pin -> `Pin Reservation` -> set `Cortex M4`
* Fill the project settings in the `Project Manager` tab. Select the `STM32CubeIDE` option in the `Toolchain / IDE` and generate the project.
* Open generated project in `STM32CubeIDE`
* Update the `main.c` file at `CM4 -> Core -> Src` with the "blinky" code:
```c
  /* USER CODE BEGIN WHILE */
  while (1)
  {
    HAL_GPIO_WritePin(LED_Y_GPIO_Port, LED_Y_Pin, GPIO_PIN_SET);
    HAL_Delay(500);
    HAL_GPIO_WritePin(LED_Y_GPIO_Port, LED_Y_Pin, GPIO_PIN_RESET);
    HAL_Delay(500);
    /* USER CODE END WHILE */

    /* USER CODE BEGIN 3 */
  }
```
* In the auto-generated `./CM4/RemoteProc/fw_cortex_m4.sh` file, replace/fix the following two lines to be compatible with the Posix shell:  
*Otherwise, the debug session will hang with the `Error executing event gdb-attach on target`*
```bash
#if [ $1 == "start" ]
if [ "$1" = "start" ]
...
#if [ $1 == "stop" ]
if [ "$1" = "stop" ]
```
* Connect the mini-USB cable to the target board to be able to debug the Cortex M4.
* In `STM32CubeIDE` specify the `Inet address` of the target board at `Run -> Debug Configurations -> Debugger -> Load Mode -> Thru Linux Core`
* In `STM32CubeIDE` update the password for the `root` user at `Window -> Preferences -> Remote Development -> Remote Connections -> Password based authentication`
* Build the `CM4` project and start the debugging session.

## Switch the LED with OpenAMP over ttyRPMSG0
* The `OPENAMP` library middleware should be already enabled from the previously generated project. Otherwise enable it in `STM32CubeMX` at `Middleware and Software Packs`.
* In each section of the `main.c` file from the previously generated project, add the following:
```c
/* USER CODE BEGIN Includes */
#include "virt_uart.h"
/* USER CODE END Includes */
```
```c
/* USER CODE BEGIN PM */
#define VUART_BUFFER_SIZE 64
#define CMD_BUFFER_SIZE 16
/* USER CODE END PM */
```
```c
/* USER CODE BEGIN PV */
VIRT_UART_HandleTypeDef huart0;
uint16_t uartWrIndex = 0;
uint16_t uartRdIndex = 0;
uint8_t uartBuffer[VUART_BUFFER_SIZE];
uint16_t cmdWrIndex = 0;
char cmdBuffer[CMD_BUFFER_SIZE];
/* USER CODE END PV */
```
```c
/* USER CODE BEGIN 0 */
void VIRT_UART0_RxCpltCallback(VIRT_UART_HandleTypeDef *huart) {
  uint16_t xferSize = huart->RxXferSize;
  uint8_t *rx = huart->pRxBuffPtr;
  while (xferSize) {
    uint16_t buffSize = VUART_BUFFER_SIZE - uartWrIndex;
    uint16_t size = buffSize < xferSize ? buffSize : xferSize;
    memcpy(&uartBuffer[uartWrIndex], rx, size);
    uartWrIndex = (uartWrIndex + size) % VUART_BUFFER_SIZE;
    rx += size;
    xferSize -= size;
  }
}

bool VIRT_UART0_ReadCommand() {
  while (uartRdIndex != (volatile uint16_t) uartWrIndex) {
    char c = uartBuffer[uartRdIndex];
    uartRdIndex = (uartRdIndex + 1) % VUART_BUFFER_SIZE;
    if (c == '\0' || c == '\r' || c == '\n') {
      if (cmdWrIndex == 0) {
        continue;
      }
      cmdBuffer[cmdWrIndex] = '\0';
      cmdWrIndex = 0;
      return true;
    }
    if (cmdWrIndex < (CMD_BUFFER_SIZE - 1)) {
      cmdBuffer[cmdWrIndex] = c;
      cmdWrIndex++;
    }
  }
  return false;
}
/* USER CODE END 0 */
```
```c
  /* USER CODE BEGIN SysInit */
  VIRT_UART_Init(&huart0);
  VIRT_UART_RegisterCallback(&huart0, VIRT_UART_RXCPLT_CB_ID,
      VIRT_UART0_RxCpltCallback);
  /* USER CODE END SysInit */
```
```c
  /* USER CODE BEGIN WHILE */
  while (1)
  {
    OPENAMP_check_for_message();
    if (VIRT_UART0_ReadCommand()) {
      if (strncmp("on", cmdBuffer, CMD_BUFFER_SIZE) == 0) {
        HAL_GPIO_WritePin(LED_Y_GPIO_Port, LED_Y_Pin, GPIO_PIN_SET);
      }
      if (strncmp("off", cmdBuffer, CMD_BUFFER_SIZE) == 0) {
        HAL_GPIO_WritePin(LED_Y_GPIO_Port, LED_Y_Pin, GPIO_PIN_RESET);
      }
    }
    /* USER CODE END WHILE */

    /* USER CODE BEGIN 3 */
  }
```
* Build the `CM4` project and start the debugging session.
* On the target device, to turn the LED on, use:
```bash
echo "on" > /dev/ttyRPMSG0
```
* To turn the LED off, use:
```bash
echo "off" > /dev/ttyRPMSG0
```
