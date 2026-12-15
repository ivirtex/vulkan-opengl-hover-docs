[**VkQueryPoolSamplingModeINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolSamplingModeINTEL.html) — Enum specifying how performance queries should be captured

Possible values of [VkQueryPoolPerformanceQueryCreateInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolPerformanceQueryCreateInfoINTEL.html)::`performanceCountersSampling` are:

```c
// Provided by VK_INTEL_performance_query
typedef enum VkQueryPoolSamplingModeINTEL {
    VK_QUERY_POOL_SAMPLING_MODE_MANUAL_INTEL = 0,
} VkQueryPoolSamplingModeINTEL;
```

## Description

- [VK\_QUERY\_POOL\_SAMPLING\_MODE\_MANUAL\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolSamplingModeINTEL.html) is the default mode in which the application calls [vkCmdBeginQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginQuery.html) and [vkCmdEndQuery](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndQuery.html) to record performance data.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkQueryPoolPerformanceQueryCreateInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolPerformanceQueryCreateInfoINTEL.html)
