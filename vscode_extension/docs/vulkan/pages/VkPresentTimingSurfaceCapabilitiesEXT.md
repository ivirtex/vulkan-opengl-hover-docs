[**VkPresentTimingSurfaceCapabilitiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingSurfaceCapabilitiesEXT.html) — Structure describing present timing capabilities of a surface

The `VkPresentTimingSurfaceCapabilitiesEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPresentTimingSurfaceCapabilitiesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 presentTimingSupported;
    VkBool32 presentAtAbsoluteTimeSupported;
    VkBool32 presentAtRelativeTimeSupported;
    VkPresentStageFlagsEXT presentStageQueries;
} VkPresentTimingSurfaceCapabilitiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentTimingSupported` indicates whether querying presentation timestamps is supported for a swapchain created from [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface`.
- `presentAtAbsoluteTimeSupported` indicates whether a swapchain created from [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface` supports presenting images with absolute times.
- `presentAtRelativeTimeSupported` indicates whether a swapchain created from [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface` supports presenting images with relative times.
- `presentStageQueries` is a bitmask of [VkPresentStageFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) indicating which present stages a swapchain created from [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html)::`surface` is able to provide timing information for.

## Description

If `presentTimingSupported` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the implementation **must** also advertise support for at least the [VK\_PRESENT\_STAGE\_QUEUE\_OPERATIONS\_END\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) present stage in `presentStageQueries`.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
