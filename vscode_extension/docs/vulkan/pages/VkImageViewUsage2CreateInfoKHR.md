[**VkImageViewUsage2CreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsage2CreateInfoKHR.html) — Specify the intended usage of an image view

The set of usages for the created image view **can** be restricted compared to the parent image’s `usage` flags by adding a `VkImageViewUsage2CreateInfoKHR` structure to the `pNext` chain of [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html).

The `VkImageViewUsage2CreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_extended_flags
typedef struct VkImageViewUsage2CreateInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkImageUsageFlags2KHR usage;
} VkImageViewUsage2CreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `usage` is a bitmask of [VkImageUsageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) specifying allowed usages of the image view.

## Description

When this structure is chained to [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) the `usage` field overrides the implicit `usage` parameter inherited from image creation time and its value is used instead for the purposes of determining the valid usage conditions of [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html).

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VkImageUsageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
