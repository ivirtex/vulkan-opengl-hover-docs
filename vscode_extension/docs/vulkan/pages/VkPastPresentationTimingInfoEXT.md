[**VkPastPresentationTimingInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingInfoEXT.html) — Structure specifying swapchain present timing query parameters

The `VkPastPresentationTimingInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPastPresentationTimingInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkPastPresentationTimingFlagsEXT flags;
    VkSwapchainKHR swapchain;
} VkPastPresentationTimingInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPastPresentationTimingFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) specifying options for queries of past presentation timing information.
- `swapchain` is the swapchain to obtain presentation timing information for.

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPastPresentationTimingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html), [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html)
