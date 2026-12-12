# STM32MP157F-DK2 CPU boost service

* [Dynamic voltage and frequency scaling (DVFS) caution](https://wiki.st.com/stm32mpu/wiki/How_to_change_the_CPU_frequency#Dynamic_voltage_and_frequency_scaling_-28DVFS-29_caution)
* [CPU Performance Scaling](https://www.kernel.org/doc/html/v4.14/admin-guide/pm/cpufreq.html)

Create a systemd service at `/etc/systemd/system/cpu-frequency-boost.service` to enable the CPU frequency boost.  
For dynamic voltage and frequency scaling (650 MHz at 1.2V, 800 MHz at 1.35V), insert the following:
```
[Unit]
Description=Service for enabling CPU Boost
ConditionPathExists=/sys/devices/system/cpu/cpufreq/boost
ConditionPathIsReadWrite=/sys/devices/system/cpu/cpufreq/boost
After=systemd-udevd.service

[Service]
Type=oneshot
ExecStart=/bin/sh -c 'echo 1 > /sys/devices/system/cpu/cpufreq/boost'
ExecStop=/bin/sh -c 'echo 0 > /sys/devices/system/cpu/cpufreq/boost'
RemainAfterExit=true

[Install]
WantedBy=multi-user.target
``` 
To achieve maximum performance (800 MHz at 1.35V), insert the following:
```
[Unit]
Description=Service for enabling CPU Boost
ConditionPathExists=/sys/devices/system/cpu/cpufreq/boost
ConditionPathIsReadWrite=/sys/devices/system/cpu/cpufreq/boost
After=systemd-udevd.service

[Service]
Type=oneshot
ExecStart=/bin/sh -c 'echo 1 > /sys/devices/system/cpu/cpufreq/boost && echo performance > /sys/devices/system/cpu/cpufreq/policy0/scaling_governor'
ExecStop=/bin/sh -c 'echo 0 > /sys/devices/system/cpu/cpufreq/boost && echo ondemand > /sys/devices/system/cpu/cpufreq/policy0/scaling_governor'
RemainAfterExit=true

[Install]
WantedBy=multi-user.target
``` 

Enable the service using the following commands:
```bash
sudo systemctl daemon-reload
sudo systemctl enable --now cpu-frequency-boost.service
```

Check the current and maximum CPU frequencies:
```bash
cat /sys/devices/system/cpu/cpufreq/policy0/scaling_cur_freq
cat /sys/devices/system/cpu/cpufreq/policy0/scaling_max_freq
```
