[**VkSetPresentConfigNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetPresentConfigNV.html) — Structure specifying present metering configuration

Present Metering evenly paces out the next `numFramesPerBatch` [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) presents. This gives smoother pacing between presents in applications with frame generation integrations.

The `VkSetPresentConfigNV` structure is defined as:

```c
// Provided by VK_NV_present_metering
typedef struct VkSetPresentConfigNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t numFramesPerBatch;
    uint32_t presentConfigFeedback;
} VkSetPresentConfigNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `numFramesPerBatch` is the number of frames to batch.
- `presentConfigFeedback` will return the success or error status.

## Description

The metering configuration applies to all swapchains in the array in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html). The configuration specified by `VkSetPresentConfigNV` applies to the next `numFramesPerBatch` calls to [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) and needs to be updated every `numFramesPerBatch` presents.

### Valid Usage

- `numFramesPerBatch` **must** not be larger than 8

## See Also

[VK\_NV\_present\_metering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_present_metering.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
