[**VkSwapchainTimeDomainPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimeDomainPropertiesEXT.html) — List of available time domains for a swapchain

The `VkSwapchainTimeDomainPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkSwapchainTimeDomainPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t timeDomainCount;
    VkTimeDomainKHR* pTimeDomains;
    uint64_t* pTimeDomainIds;
} VkSwapchainTimeDomainPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `timeDomainCount` is an integer related to the number of time domains available or queried, as described below.
- `pTimeDomains` is a pointer to an array of [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html) values representing time domains that are available for the swapchain.
- `pTimeDomainIds` is a pointer to an array of unique identifiers for each time domain.

## Description

When calling [vkGetSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html), if `pTimeDomains` is `NULL` and `pTimeDomainIds` is `NULL`, then the number of time domains supported for the given `swapchain` is returned in `timeDomainCount`. Otherwise, `timeDomainCount` **must** specify the number of elements in `pTimeDomains` and `pTimeDomainIds`, and on return is overwritten with the number of values actually written to each array.

Implementations **must** advertise support for at least one time domain of [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html).

> Due to the dynamic nature of their underlying `VkSurfaceKHR` properties, swapchains may need to expose multiple swapchain-local opaque time domains using the same [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html) value over time, for example when a surface is moved from one display hardware to another. Arbitrary identifiers, provided in `pTimeDomainIds`, are used by the implementation to differentiate opaque time domains of identical scopes.

### Valid Usage

- `pTimeDomains` and `pTimeDomainIds` **must** both be `NULL` or both not be `NULL`
- If `pTimeDomains` and `pTimeDomainIds` are not `NULL`, then `timeDomainCount` **must** not be zero

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html), [vkGetSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html)
