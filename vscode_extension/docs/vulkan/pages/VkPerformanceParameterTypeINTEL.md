[**VkPerformanceParameterTypeINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html) — Parameters that can be queried

Possible values of [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html)::`parameter`, specifying a performance query feature, are:

```c
// Provided by VK_INTEL_performance_query
typedef enum VkPerformanceParameterTypeINTEL {
    VK_PERFORMANCE_PARAMETER_TYPE_HW_COUNTERS_SUPPORTED_INTEL = 0,
    VK_PERFORMANCE_PARAMETER_TYPE_STREAM_MARKER_VALID_BITS_INTEL = 1,
} VkPerformanceParameterTypeINTEL;
```

## Description

- [VK\_PERFORMANCE\_PARAMETER\_TYPE\_HW\_COUNTERS\_SUPPORTED\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html) has a boolean result which tells whether hardware counters can be captured.
- [VK\_PERFORMANCE\_PARAMETER\_TYPE\_STREAM\_MARKER\_VALID\_BITS\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html) has a 32-bit integer result which tells how many bits can be written into the `VkPerformanceValueINTEL` value.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html)
