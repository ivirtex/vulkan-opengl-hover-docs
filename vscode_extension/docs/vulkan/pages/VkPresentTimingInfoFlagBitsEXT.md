[**VkPresentTimingInfoFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) — Bitmask specifying present timing info flags

Bits which **can** be set in [VkPresentTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoEXT.html)::`flags`, specifying options for how to interpret timing information:

```c
// Provided by VK_EXT_present_timing
typedef enum VkPresentTimingInfoFlagBitsEXT {
    VK_PRESENT_TIMING_INFO_PRESENT_AT_RELATIVE_TIME_BIT_EXT = 0x00000001,
    VK_PRESENT_TIMING_INFO_PRESENT_AT_NEAREST_REFRESH_CYCLE_BIT_EXT = 0x00000002,
} VkPresentTimingInfoFlagBitsEXT;
```

## Description

- [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_RELATIVE\_TIME\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) specifies that `VkPresentTimingInfoEXT`::`targetTime` is to be interpreted as a relative time from the previous presentation’s [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_VISIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) stage. If the `swapchain` has never been used to present an image, the provided `targetTime` is ignored.
- [VK\_PRESENT\_TIMING\_INFO\_PRESENT\_AT\_NEAREST\_REFRESH\_CYCLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagBitsEXT.html) specifies that the application would prefer the image to be presented earlier than the time specified in `VkPresentTimingInfoEXT`::`targetTime` if that time falls within the first half of a refresh cycle. In that case, the presentation engine **may** choose to display the image at the start of that refresh cycle.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPresentTimingInfoFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimingInfoFlagsEXT.html)
