[**VkSetLatencyMarkerInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetLatencyMarkerInfoNV.html) — Structure specifying the parameters of vkSetLatencyMarkerNV

The `VkSetLatencyMarkerInfoNV` structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkSetLatencyMarkerInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint64_t presentID;
    VkLatencyMarkerNV marker;
} VkSetLatencyMarkerInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentID` is the application-defined identifier of the application-rendered frame that this marker belongs to. A single application-rendered frame **may** correspond to multiple `vkQueuePresentKHR` calls. It is not related to presentIds passed via [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html)::`pPresentIds` or [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html)::`pPresentIds`.
- `marker` is the type of timestamp to be recorded.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencyMarkerNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSetLatencyMarkerNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerNV.html)
