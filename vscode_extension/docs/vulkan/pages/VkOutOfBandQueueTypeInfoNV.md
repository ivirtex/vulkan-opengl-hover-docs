[**VkOutOfBandQueueTypeInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html) — Structure used to describe the queue that is being marked as Out of Band

The [VkOutOfBandQueueTypeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkOutOfBandQueueTypeInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkOutOfBandQueueTypeNV queueType;
} VkOutOfBandQueueTypeInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queueType` describes the usage of the queue to be marked as out of band.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkOutOfBandQueueTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkQueueNotifyOutOfBandNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueNotifyOutOfBandNV.html)
