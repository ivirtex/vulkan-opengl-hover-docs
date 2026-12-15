[**VkGetLatencyMarkerInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGetLatencyMarkerInfoNV.html) — Structure specifying the parameters of vkGetLatencyTimingsNV

The `VkGetLatencyMarkerInfoNV` structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkGetLatencyMarkerInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t timingCount;
    VkLatencyTimingsFrameReportNV* pTimings;
} VkGetLatencyMarkerInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is either `NULL` or a pointer to a structure extending this structure.
- `timingCount` is an integer related to the number of previous frames of latency data available or queried, as described below.
- `pTimings` is either `NULL` or a pointer to an array of [VkLatencyTimingsFrameReportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html) structures.

## Description

If `pTimings` is `NULL` then the maximum number of queryable frame data is returned in `timingCount`. Otherwise, `timingCount` **must** be set by the application to the number of elements in the `pTimings` array, and on return is overwritten with the number of values actually written to `pTimings`. The elements of `pTimings` are arranged in the order they were requested in, with the oldest data in the first entry.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkLatencyTimingsFrameReportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyTimingsFrameReportNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetLatencyTimingsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetLatencyTimingsNV.html)
