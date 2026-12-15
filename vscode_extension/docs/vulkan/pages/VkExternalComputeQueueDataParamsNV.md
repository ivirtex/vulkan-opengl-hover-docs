[**VkExternalComputeQueueDataParamsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDataParamsNV.html) — Structure specifying parameters for implementation-specific data retrieval from the external compute queue

The `VkExternalComputeQueueDataParamsNV` structure is defined as:

```c
// Provided by VK_NV_external_compute_queue
typedef struct VkExternalComputeQueueDataParamsNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t deviceIndex;
} VkExternalComputeQueueDataParamsNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `deviceIndex` is the index of the device within a device group that the data is being queried for. This is ignored if device groups are not utilized.

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html)
