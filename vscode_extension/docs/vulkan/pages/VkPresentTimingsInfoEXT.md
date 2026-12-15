[**VkPresentTimingsInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingsInfoEXT.html) — Array of VkPresentTimingInfoEXT to chain with VkPresentInfoKHR

When the [`presentAtAbsoluteTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtAbsoluteTime) or [`presentAtRelativeTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtRelativeTime) feature is enabled, an application **can** instruct the presentation engine to attempt to display an image at a specified time, or for a minimum duration, by including the `VkPresentTimingsInfoEXT` structure in the `pNext` chain of the [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) structure.

The `VkPresentTimingsInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPresentTimingsInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t swapchainCount;
    const VkPresentTimingInfoEXT* pTimingInfos;
} VkPresentTimingsInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `swapchainCount` is the number of swapchains being presented to by this command.
- `pTimingInfos` is `NULL` or a pointer to an array of `VkPresentTimingInfoEXT` elements with `swapchainCount` entries. If not `NULL`, each element of `pTimingInfos` contains timing information for the presentation of the image corresponding to the entry in the `VkPresentInfoKHR`::`pImageIndices` array.

### Valid Usage

- `swapchainCount` **must** be equal to [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)::`swapchainCount`
- All swapchains in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)::`pSwapchains` **must** have been created with the [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html)::`flags` field containing [VK\_SWAPCHAIN\_CREATE\_PRESENT\_TIMING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)
- For each member of `VkPresentInfoKHR`::`pSwapchains`, if the associated [VkPresentTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html)::`targetTime` is not zero, the swapchain’s current present mode **must** be [VK\_PRESENT\_MODE\_FIFO\_LATEST\_READY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VK\_PRESENT\_MODE\_FIFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) or [VK\_PRESENT\_MODE\_FIFO\_RELAXED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html)

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPresentTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
