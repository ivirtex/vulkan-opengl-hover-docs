[**VkPastPresentationTimingPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingPropertiesEXT.html) — Structure containing details about a swapchain past presentation activity

The `VkPastPresentationTimingPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPastPresentationTimingPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint64_t timingPropertiesCounter;
    uint64_t timeDomainsCounter;
    uint32_t presentationTimingCount;
    VkPastPresentationTimingEXT* pPresentationTimings;
} VkPastPresentationTimingPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `timingPropertiesCounter` is a 64-bit unsigned integer set by the implementation to the current value of the swapchain’s internal timing properties counter.
- `timeDomainsCounter` is a 64-bit unsigned integer set by the implementation to the current value of the swapchain’s internal time domains list counter.
- `presentationTimingCount` is an integer related to the number of [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html) structures available or queried, as described below.
- `pPresentationTimings` is `NULL` or a pointer to an array of [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html) structures.

## Description

When calling [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html), if `pPresentationTimings` is `NULL`, then the number of available timing records for the given `swapchain` is returned in `presentationTimingCount`. Otherwise, `presentationTimingCount` **must** specify the number of elements in the `pPresentationTimings` array, and on return is overwritten with the number of structures actually written to `pPresentationTimings`.

If [VK\_PAST\_PRESENTATION\_TIMING\_ALLOW\_PARTIAL\_RESULTS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) is specified in [VkPastPresentationTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingInfoEXT.html)::`flags`, `vkGetPastPresentationTimingEXT` **may** return incomplete results, containing only information for a subset of the requested present stages. Further calls to `vkGetPastPresentationTimingEXT` will keep providing all available results for a previously incomplete entry until it is complete.

The implementation **must** return a [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html) for every [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) referencing `swapchain` where a non-zero [VkPresentTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html)::`presentStageQueries` was specified and at least one present stage has available results.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html)
