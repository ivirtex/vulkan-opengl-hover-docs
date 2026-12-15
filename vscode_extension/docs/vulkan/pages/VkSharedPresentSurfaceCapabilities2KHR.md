[**VkSharedPresentSurfaceCapabilities2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharedPresentSurfaceCapabilities2KHR.html) — Structure describing capabilities of a surface for shared presentation

The `VkSharedPresentSurfaceCapabilities2KHR` structure is defined as:

```c
// Provided by VK_KHR_extended_flags with VK_KHR_shared_presentable_image
typedef struct VkSharedPresentSurfaceCapabilities2KHR {
    VkStructureType sType;
    void* pNext;
    VkImageUsageFlags2KHR sharedPresentSupportedUsageFlags;
} VkSharedPresentSurfaceCapabilities2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `sharedPresentSupportedUsageFlags` is a bitmask of [VkImageUsageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) representing the ways the application **can** use the shared presentable image from a swapchain created with [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) set to [VK\_PRESENT\_MODE\_SHARED\_DEMAND\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) or [VK\_PRESENT\_MODE\_SHARED\_CONTINUOUS\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) for the surface on the specified device. [VK\_IMAGE\_USAGE\_2\_COLOR\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) **must** be included in the set but implementations **may** support additional usages.

## Description

This structure **can** be included in the `pNext` chain of [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html) to determine supported usage when using [VK\_PRESENT\_MODE\_SHARED\_DEMAND\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) or [VK\_PRESENT\_MODE\_SHARED\_CONTINUOUS\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) presentation mode.

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VK\_KHR\_shared\_presentable\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shared_presentable_image.html), [VkImageUsageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
