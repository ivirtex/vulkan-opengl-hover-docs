[**VkQueryLowLatencySupportNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryLowLatencySupportNV.html) — Structure used for NVIDIA Reflex Support

The `VkQueryLowLatencySupportNV` structure is defined as:

```c
// Provided by VK_NV_low_latency
typedef struct VkQueryLowLatencySupportNV {
    VkStructureType sType;
    const void* pNext;
    void* pQueriedLowLatencyData;
} VkQueryLowLatencySupportNV;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pQueriedLowLatencyData` is used for NVIDIA Reflex Support.

## See Also

[VK\_NV\_low\_latency](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
