[**VkPresentTimingInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html) — Specifies per-present timing information

The `VkPresentTimingInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPresentTimingInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkPresentTimingInfoFlagsEXT flags;
    uint64_t targetTime;
    uint64_t timeDomainId;
    VkPresentStageFlagsEXT presentStageQueries;
    VkPresentStageFlagsEXT targetTimeDomainPresentStage;
} VkPresentTimingInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPresentTimingInfoFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) specifying options for how to interpret the timing information.
- `targetTime` is zero or a value specifying the target present time or duration, in nanoseconds, of the presentation request.
- `timeDomainId` is the id of the time domain used to specify the absolute target present time and the timing results obtained in a subsequent [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html) call for the current presentation request.
- `presentStageQueries` is zero or a valid [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html) value indicating which present stages the presentation engine will collect timing information for.
- `targetTimeDomainPresentStage` is a valid [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html) specifying a single present stage used to interpret `targetTime`.

## Description

If `targetTime` is not zero, the implementation attempts to align the [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_VISIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) present stage of that presentation request with the time specified in `targetTime` according to the time domain used. If [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_NEAREST\_REFRESH\_CYCLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) is not set in `flags`, it indicates that the application would strictly prefer the image to not be visible before `targetTime` has lapsed.

If `targetTime` is not zero and `timeDomainId` is associated with a [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) time domain, `targetTimeDomainPresentStage` is used to specify which present stage’s time domain `targetTime` is specified for. Otherwise, `targetTimeDomainPresentStage` is ignored.

If `presentStageQueries` is not zero, a slot in the swapchain’s internal results queue is reserved to hold the requested present timing data until the application retrieves them. If no slots are available, or if [vkSetSwapchainPresentTimingQueueSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetSwapchainPresentTimingQueueSizeEXT.html) was never called, presentation fails and returns [VK\_ERROR\_PRESENT\_TIMING\_QUEUE\_FULL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> Some platforms, due to hardware or system limitations, **may** not be able to accurately time `targetTime` with the actual physical event of the image becoming visible on the display. However, those timing capabilities **may** still be useful and result in improved animation quality.
>
> As such, the [`presentAtAbsoluteTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtAbsoluteTime) and [`presentAtRelativeTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtRelativeTime) features do not provide a strict guarantee regarding the completion of the [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_VISIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) present stage relative to the `targetTime`, and implementations **must** strive to make it as consistent and accurate as possible.

> Applications that specify an absolute present time **should** regularly rebase their calculations for their next target time on the feedback from [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html) to compensate for accumulated precision errors or potential clock drift. It is recommended that when targeting the time of a vertical blanking period, applications set [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_NEAREST\_REFRESH\_CYCLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) to allow the implementation to compensate for small precision errors that may cause an image to be displayed one refresh cycle later than intended.
>
> Some implementations **may** not provide timing data for the [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_VISIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) present stage. Applications **should** use the supported present stage nearest to it to compute a desired target presentation time.

### Valid Usage

- If `targetTime` is not zero and `flags` does not contain [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_RELATIVE\_TIME\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html), the [`presentAtAbsoluteTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtAbsoluteTime) feature **must** be enabled and the `presentAtAbsoluteTimeSupported` member of the `VkPresentTimingSurfaceCapabilitiesEXT` returned by `vkGetPhysicalDeviceSurfaceCapabilities2KHR` for the surface associated with the swapchain **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If `targetTime` is not zero and `flags` contains [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_RELATIVE\_TIME\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html), the [`presentAtRelativeTime`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentAtRelativeTime) feature **must** be enabled and the `presentAtRelativeTimeSupported` member of the `VkPresentTimingSurfaceCapabilitiesEXT` returned by `vkGetPhysicalDeviceSurfaceCapabilities2KHR` for the surface associated with the swapchain **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If `timeDomainId` is associated with a [VK\_TIME\_DOMAIN\_PRESENT\_STAGE\_LOCAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html) time domain, and `targetTime` is not zero, `targetTimeDomainPresentStage` **must** be a single `VkPresentStageFlagsEXT` value
- `timeDomainId` **must** be an id previously returned by [vkGetSwapchainTimeDomainPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimeDomainPropertiesEXT.html)

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html), [VkPresentTimingInfoFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagsEXT.html), [VkPresentTimingsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingsInfoEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
