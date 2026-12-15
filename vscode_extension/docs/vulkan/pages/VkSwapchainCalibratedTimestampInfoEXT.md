[**VkSwapchainCalibratedTimestampInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCalibratedTimestampInfoEXT.html) — Structure specifying the swapchain to calibrate a swapchain-local timestamp query

The `VkSwapchainCalibratedTimestampInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkSwapchainCalibratedTimestampInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkSwapchainKHR swapchain;
    VkPresentStageFlagsEXT presentStage;
    uint64_t timeDomainId;
} VkSwapchainCalibratedTimestampInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `swapchain` is the swapchain to retrieve the swapchain-local timestamp from.
- `presentStage` is zero or a [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html) value used to identify a single present stage when calibrating a timestamp in the [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) time domain.
- `timeDomainId` is the id for the opaque time domain being calibrated.

## Description

`timeDomainId` **must** be an id previously reported by [vkGetSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html) for `swapchain`. If the `timeDomainId` is no longer supported by the `swapchain`, implementations **may** report zero as the calibrated timestamp value.

### Valid Usage

- If the `timeDomain` member of the [VkCalibratedTimestampInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCalibratedTimestampInfoKHR.html) structure in this structure’s `pNext` chain is [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html), `presentStage` **must** specify one and only one present stage

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
