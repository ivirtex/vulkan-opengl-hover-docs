[**VkTimeDomainKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html) — Supported time domains

The set of supported time domains consists of:

```c
// Provided by VK_KHR_calibrated_timestamps
typedef enum VkTimeDomainKHR {
    VK_TIME_DOMAIN_DEVICE_KHR = 0,
    VK_TIME_DOMAIN_CLOCK_MONOTONIC_KHR = 1,
    VK_TIME_DOMAIN_CLOCK_MONOTONIC_RAW_KHR = 2,
    VK_TIME_DOMAIN_QUERY_PERFORMANCE_COUNTER_KHR = 3,
  // Provided by VK_EXT_present_timing
    VK_TIME_DOMAIN_PRESENT_STAGE_LOCAL_EXT = 1000208000,
  // Provided by VK_EXT_present_timing
    VK_TIME_DOMAIN_SWAPCHAIN_LOCAL_EXT = 1000208001,
  // Provided by VK_EXT_calibrated_timestamps
    VK_TIME_DOMAIN_DEVICE_EXT = VK_TIME_DOMAIN_DEVICE_KHR,
  // Provided by VK_EXT_calibrated_timestamps
    VK_TIME_DOMAIN_CLOCK_MONOTONIC_EXT = VK_TIME_DOMAIN_CLOCK_MONOTONIC_KHR,
  // Provided by VK_EXT_calibrated_timestamps
    VK_TIME_DOMAIN_CLOCK_MONOTONIC_RAW_EXT = VK_TIME_DOMAIN_CLOCK_MONOTONIC_RAW_KHR,
  // Provided by VK_EXT_calibrated_timestamps
    VK_TIME_DOMAIN_QUERY_PERFORMANCE_COUNTER_EXT = VK_TIME_DOMAIN_QUERY_PERFORMANCE_COUNTER_KHR,
} VkTimeDomainKHR;
```

```c
// Provided by VK_EXT_calibrated_timestamps
// Equivalent to VkTimeDomainKHR
typedef VkTimeDomainKHR VkTimeDomainEXT;
```

## Description

- [VK\_TIME\_DOMAIN\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies the device time domain. Timestamp values in this time domain use the same units and are comparable with device timestamp values captured using [vkCmdWriteTimestamp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp.html) or [vkCmdWriteTimestamp2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html) and are defined to be incrementing according to the [`timestampPeriod`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-timestampPeriod) of the device.
- [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies a time domain unique to a particular swapchain and a specific present stage. Timestamp values in this time domain are in units of nanoseconds and are comparable only with other values from the same swapchain and present stage.
- [VK\_TIME\_DOMAIN\_SWAPCHAIN\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies a time domain unique to a particular swapchain. Timestamp values in this time domain are in units of nanoseconds and are comparable only with other values from the same swapchain.
- [VK\_TIME\_DOMAIN\_CLOCK\_MONOTONIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies the CLOCK\_MONOTONIC time domain available on POSIX platforms. Timestamp values in this time domain are in units of nanoseconds and are comparable with platform timestamp values captured using the POSIX clock\_gettime API as computed by this example:

> An implementation supporting `VK_KHR_calibrated_timestamps` or `VK_EXT_calibrated_timestamps` will use the same time domain for all its [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) so that timestamp values reported for [VK\_TIME\_DOMAIN\_DEVICE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) can be matched to any timestamp captured through [vkCmdWriteTimestamp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp.html) or [vkCmdWriteTimestamp2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html) .

```c
struct timespec tv;
clock_gettime(CLOCK_MONOTONIC, &tv);
return tv.tv_nsec + tv.tv_sec*1000000000ull;
```

- [VK\_TIME\_DOMAIN\_CLOCK\_MONOTONIC\_RAW\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies the CLOCK\_MONOTONIC\_RAW time domain available on POSIX platforms. Timestamp values in this time domain are in units of nanoseconds and are comparable with platform timestamp values captured using the POSIX clock\_gettime API as computed by this example:

```c
struct timespec tv;
clock_gettime(CLOCK_MONOTONIC_RAW, &tv);
return tv.tv_nsec + tv.tv_sec*1000000000ull;
```

- [VK\_TIME\_DOMAIN\_QUERY\_PERFORMANCE\_COUNTER\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) specifies the performance counter (QPC) time domain available on Windows. Timestamp values in this time domain are in the same units as those provided by the Windows QueryPerformanceCounter API and are comparable with platform timestamp values captured using that API as computed by this example:

```c
LARGE_INTEGER counter;
QueryPerformanceCounter(&counter);
return counter.QuadPart;
```

## See Also

[VK\_EXT\_calibrated\_timestamps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_calibrated_timestamps.html), [VK\_KHR\_calibrated\_timestamps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_calibrated_timestamps.html), [VkCalibratedTimestampInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCalibratedTimestampInfoKHR.html), [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html), [VkSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimeDomainPropertiesEXT.html), [vkGetPhysicalDeviceCalibrateableTimeDomainsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCalibrateableTimeDomainsKHR.html), [vkGetPhysicalDeviceCalibrateableTimeDomainsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCalibrateableTimeDomainsKHR.html)
