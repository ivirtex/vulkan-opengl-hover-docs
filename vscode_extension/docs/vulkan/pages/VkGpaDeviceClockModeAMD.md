[**VkGpaDeviceClockModeAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) — Enum providing the clock mode or query

Values which **can** be set in [VkGpaDeviceClockModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) are:

```c
// Provided by VK_AMD_gpa_interface
typedef enum VkGpaDeviceClockModeAMD {
    VK_GPA_DEVICE_CLOCK_MODE_DEFAULT_AMD = 0,
    VK_GPA_DEVICE_CLOCK_MODE_QUERY_AMD = 1,
    VK_GPA_DEVICE_CLOCK_MODE_PROFILING_AMD = 2,
    VK_GPA_DEVICE_CLOCK_MODE_MIN_MEMORY_AMD = 3,
    VK_GPA_DEVICE_CLOCK_MODE_MIN_ENGINE_AMD = 4,
    VK_GPA_DEVICE_CLOCK_MODE_PEAK_AMD = 5,
} VkGpaDeviceClockModeAMD;
```

## Description

- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_DEFAULT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that device clocks and other power settings are restored to their default values.
- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_QUERY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that the current clock values should be queried, with no new values set.
- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_PROFILING\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that clocks are set to a constant amount which is known to be power and thermal sustainable. The engine/memory clock ratio will be kept the same as much as possible.
- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_MIN\_MEMORY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that the memory clock is set to the lowest available level and the engine clock is set to a thermal and power sustainable level.
- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_MIN\_ENGINE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that the engine clock is set to the lowest available level and the memory clock is set to a thermal and power sustainable level.
- [VK\_GPA\_DEVICE\_CLOCK\_MODE\_PEAK\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html) specifies that the clocks are set to maximum when possible and fans set to maximum. Under power and thermal constraints device will clock down.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaDeviceClockModeInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeInfoAMD.html)
