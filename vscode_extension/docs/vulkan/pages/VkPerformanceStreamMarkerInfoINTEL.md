[**VkPerformanceStreamMarkerInfoINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceStreamMarkerInfoINTEL.html) — Structure specifying stream performance markers

The `VkPerformanceStreamMarkerInfoINTEL` structure is defined as:

```c
// Provided by VK_INTEL_performance_query
typedef struct VkPerformanceStreamMarkerInfoINTEL {
    VkStructureType sType;
    const void* pNext;
    uint32_t marker;
} VkPerformanceStreamMarkerInfoINTEL;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `marker` is the marker value that will be recorded into the reports consumed by an external application.

### Valid Usage

- The value written by the application into `marker` **must** only use the valid bits as reported by [vkGetPerformanceParameterINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPerformanceParameterINTEL.html) with the [VK\_PERFORMANCE\_PARAMETER\_TYPE\_STREAM\_MARKER\_VALID\_BITS\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceParameterTypeINTEL.html)

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetPerformanceStreamMarkerINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPerformanceStreamMarkerINTEL.html)
