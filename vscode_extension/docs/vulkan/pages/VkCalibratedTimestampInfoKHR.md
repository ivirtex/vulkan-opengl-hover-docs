[**VkCalibratedTimestampInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCalibratedTimestampInfoKHR.html) — Structure specifying the input parameters of a calibrated timestamp query

The `VkCalibratedTimestampInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_calibrated_timestamps
typedef struct VkCalibratedTimestampInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkTimeDomainKHR timeDomain;
} VkCalibratedTimestampInfoKHR;
```

```c
// Provided by VK_EXT_calibrated_timestamps
// Equivalent to VkCalibratedTimestampInfoKHR
typedef VkCalibratedTimestampInfoKHR VkCalibratedTimestampInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `timeDomain` is a [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html) value specifying the time domain from which the calibrated timestamp value should be returned.

### Valid Usage

- `timeDomain` **must** be one of the [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html) values returned by [vkGetPhysicalDeviceCalibrateableTimeDomainsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCalibrateableTimeDomainsKHR.html)
- If `timeDomain` is [VK\_TIME\_DOMAIN\_SWAPCHAIN\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) or [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html), the `pNext` chain **must** include a [VkSwapchainCalibratedTimestampInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCalibratedTimestampInfoEXT.html) structure

## See Also

[VK\_EXT\_calibrated\_timestamps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_calibrated_timestamps.html), [VK\_KHR\_calibrated\_timestamps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_calibrated_timestamps.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html), [vkGetCalibratedTimestampsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCalibratedTimestampsKHR.html), [vkGetCalibratedTimestampsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCalibratedTimestampsKHR.html)
