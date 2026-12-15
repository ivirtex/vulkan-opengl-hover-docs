[**VkPastPresentationTimingEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html) — Structure containing timing information about a previously-presented image

The `VkPastPresentationTimingEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPastPresentationTimingEXT {
    VkStructureType sType;
    void* pNext;
    uint64_t presentId;
    uint64_t targetTime;
    uint32_t presentStageCount;
    VkPresentStageTimeEXT* pPresentStages;
    VkTimeDomainKHR timeDomain;
    uint64_t timeDomainId;
    VkBool32 reportComplete;
} VkPastPresentationTimingEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentId` is zero or a value that was given to a previous `vkQueuePresentKHR` command via [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html)::`pPresentIds`.
- `targetTime` is the application-provided target absolute time or duration of the associated presentation request in [VkPresentTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html)::`targetTime`.
- `presentStageCount` is a count of items contained in `pPresentStages`.
- `pPresentStages` is a pointer to an array of [VkPresentStageTimeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageTimeEXT.html) providing timing information for the presentation request associated with `presentId`.
- `timeDomain` is the time domain used by the presentation engine to report times in `pPresentStages`.
- `timeDomainId` is the id associated with `timeDomain`.
- `reportComplete` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the presentation engine has reported all the requested results in `pPresentStages`.

## Description

When calling [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html), the implementation sets `presentStageCount` to the number of present stages it has written results for. If [VK\_PAST\_PRESENTATION\_TIMING\_ALLOW\_PARTIAL\_RESULTS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) was specified in [VkPastPresentationTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingInfoEXT.html)::`flags`, the implementation **may** return an incomplete report containing fewer present stage results than were queried by the associated presentation request. Otherwise, results for all the present stages queried by the presentation request are written by the implementation.

Timing information for some present stages **may** have a time value of 0, indicating that results for that present stage are not available.

For systems with multiple entities operating within the presentation engine, such as multiple displays, `pPresentStages` will return timing results for one entity which has been affected by the presentation.

`timeDomainId` **may** be different than the time domain that was specified in `VkPresentTimingInfoEXT`::`timeDomainId` if the requirements for using this time domain could not be met at the time the presentation engine processed the presentation request. In such a case, the presentation engine **may** pick a time domain to fall back to, if one is available, and report results in that domain. Applications **can** continue to use this fallback time domain in future `vkQueuePresentKHR` calls, or they **can** call [vkGetSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html) to choose from the currently supported time domains.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkPastPresentationTimingPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingPropertiesEXT.html), [VkPresentStageTimeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageTimeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html)
