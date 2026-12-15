[**VkLatencySleepModeInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepModeInfoNV.html) — Structure to set low latency mode

The `VkLatencySleepModeInfoNV` structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkLatencySleepModeInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkBool32 lowLatencyMode;
    VkBool32 lowLatencyBoost;
    uint32_t minimumIntervalUs;
} VkLatencySleepModeInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `lowLatencyMode` is the toggle to enable or disable low latency mode.
- `lowLatencyBoost` allows an application to hint to the GPU to increase performance to provide additional latency savings at a cost of increased power consumption.
- `minimumIntervalUs` is the microseconds between [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) calls for a given swapchain that [vkLatencySleepNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkLatencySleepNV.html) will enforce.

## Description

If `lowLatencyMode` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), `lowLatencyBoost` will still hint to the GPU to increase its power state and `vkLatencySleepNV` will still enforce `minimumIntervalUs` between `vkQueuePresentKHR` calls.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSetLatencySleepModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencySleepModeNV.html)
