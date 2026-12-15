[**VkPerformanceOverrideTypeINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideTypeINTEL.html) — Performance override type

Possible values of [VkPerformanceOverrideInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideInfoINTEL.html)::`type`, specifying performance override types, are:

```c
// Provided by VK_INTEL_performance_query
typedef enum VkPerformanceOverrideTypeINTEL {
    VK_PERFORMANCE_OVERRIDE_TYPE_NULL_HARDWARE_INTEL = 0,
    VK_PERFORMANCE_OVERRIDE_TYPE_FLUSH_GPU_CACHES_INTEL = 1,
} VkPerformanceOverrideTypeINTEL;
```

## Description

- [VK\_PERFORMANCE\_OVERRIDE\_TYPE\_NULL\_HARDWARE\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideTypeINTEL.html) turns all rendering operations into noop.
- [VK\_PERFORMANCE\_OVERRIDE\_TYPE\_FLUSH\_GPU\_CACHES\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideTypeINTEL.html) stalls the stream of commands until all previously emitted commands have completed and all caches have been flushed and invalidated.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkPerformanceOverrideInfoINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceOverrideInfoINTEL.html)
