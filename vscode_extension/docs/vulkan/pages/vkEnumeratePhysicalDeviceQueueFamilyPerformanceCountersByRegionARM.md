[**vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM.html) — Reports properties of the by region performance counters available on a queue family of a device

To enumerate the by region performance counters available on a queue family of a physical device, call:

```c
// Provided by VK_ARM_performance_counters_by_region
VkResult vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM(
    VkPhysicalDevice physicalDevice,
    uint32_t queueFamilyIndex,
    uint32_t* pCounterCount,
    VkPerformanceCounterARM* pCounters,
    VkPerformanceCounterDescriptionARM* pCounterDescriptions);
```

## Parameters

- `physicalDevice` is the handle to the physical device whose queue family by region performance counter properties will be queried.
- `queueFamilyIndex` is the index into the queue family of the physical device we want to get properties for.
- `pCounterCount` is a pointer to an integer related to the number of counters available or queried, as described below.
- `pCounters` is either `NULL` or a pointer to an array of [VkPerformanceCounterARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterARM.html) structures.
- `pCounterDescriptions` is either `NULL` or a pointer to an array of [VkPerformanceCounterDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionARM.html) structures.

## Description

If `pCounters` is `NULL` and `pCounterDescriptions` is `NULL`, then the number of counters available is returned in `pCounterCount`. Otherwise, `pCounterCount` **must** point to a variable set by the application to the number of elements in the `pCounters`, `pCounterDescriptions`, or both arrays and on return the variable is overwritten with the number of structures actually written out. If `pCounterCount` is less than the number of counters available, at most `pCounterCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available counters were returned.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_performance\_counters\_by\_region](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_performance_counters_by_region.html), [VkPerformanceCounterARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterARM.html), [VkPerformanceCounterDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionARM.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
