[**VkQueryPoolPerformanceQueryCreateInfoINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolPerformanceQueryCreateInfoINTEL.html) — Structure specifying parameters to create a pool of performance queries

The `VkQueryPoolPerformanceQueryCreateInfoINTEL` structure is defined as:

```c
// Provided by VK_INTEL_performance_query
typedef struct VkQueryPoolPerformanceQueryCreateInfoINTEL {
    VkStructureType sType;
    const void* pNext;
    VkQueryPoolSamplingModeINTEL performanceCountersSampling;
} VkQueryPoolPerformanceQueryCreateInfoINTEL;
```

```c
// Provided by VK_INTEL_performance_query
// Equivalent to VkQueryPoolPerformanceQueryCreateInfoINTEL
typedef VkQueryPoolPerformanceQueryCreateInfoINTEL VkQueryPoolCreateInfoINTEL;
```

## Members

To create a pool for Intel performance queries, set [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html)::`queryType` to [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) and add a `VkQueryPoolPerformanceQueryCreateInfoINTEL` structure to the `pNext` chain of the [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html) structure.

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `performanceCountersSampling` describes how performance queries should be captured.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkQueryPoolSamplingModeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolSamplingModeINTEL.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
