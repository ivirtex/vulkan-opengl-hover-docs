[**VkOutOfBandQueueTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html) — Type of out of band queue

The [VkOutOfBandQueueTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html) enum is defined as:

```c
// Provided by VK_NV_low_latency2
typedef enum VkOutOfBandQueueTypeNV {
    VK_OUT_OF_BAND_QUEUE_TYPE_RENDER_NV = 0,
    VK_OUT_OF_BAND_QUEUE_TYPE_PRESENT_NV = 1,
} VkOutOfBandQueueTypeNV;
```

## Description

The members of the [VkOutOfBandQueueTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html) are used to describe the queue type in [VkOutOfBandQueueTypeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html) as described below:

- [VK\_OUT\_OF\_BAND\_QUEUE\_TYPE\_RENDER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html) specifies that work will be submitted to this queue.
- [VK\_OUT\_OF\_BAND\_QUEUE\_TYPE\_PRESENT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeNV.html) specifies that this queue will be presented from.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkOutOfBandQueueTypeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html)
