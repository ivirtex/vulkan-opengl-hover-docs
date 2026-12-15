[**VkPerformanceCounterStorageKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) — Supported counter storage types

Performance counters have an associated storage. This storage describes the payload of a counter result.

The performance counter storage types which **may** be returned in [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)::`storage` are:

```c
// Provided by VK_KHR_performance_query
typedef enum VkPerformanceCounterStorageKHR {
    VK_PERFORMANCE_COUNTER_STORAGE_INT32_KHR = 0,
    VK_PERFORMANCE_COUNTER_STORAGE_INT64_KHR = 1,
    VK_PERFORMANCE_COUNTER_STORAGE_UINT32_KHR = 2,
    VK_PERFORMANCE_COUNTER_STORAGE_UINT64_KHR = 3,
    VK_PERFORMANCE_COUNTER_STORAGE_FLOAT32_KHR = 4,
    VK_PERFORMANCE_COUNTER_STORAGE_FLOAT64_KHR = 5,
} VkPerformanceCounterStorageKHR;
```

## Description

- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_INT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 32-bit signed integer.
- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_INT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 64-bit signed integer.
- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_UINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 32-bit unsigned integer.
- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_UINT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 64-bit unsigned integer.
- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 32-bit floating-point.
- [VK\_PERFORMANCE\_COUNTER\_STORAGE\_FLOAT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterStorageKHR.html) - the performance counter storage is a 64-bit floating-point.

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkPerformanceCounterKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterKHR.html)
