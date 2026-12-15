[**VkPastPresentationTimingFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) — Bitmask specifying past presentation timing query flags

Bits which **can** be set in [VkPastPresentationTimingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingInfoEXT.html)::`flags`, specifying options for queries of past presentation timing information, are:

```c
// Provided by VK_EXT_present_timing
typedef enum VkPastPresentationTimingFlagBitsEXT {
    VK_PAST_PRESENTATION_TIMING_ALLOW_PARTIAL_RESULTS_BIT_EXT = 0x00000001,
    VK_PAST_PRESENTATION_TIMING_ALLOW_OUT_OF_ORDER_RESULTS_BIT_EXT = 0x00000002,
} VkPastPresentationTimingFlagBitsEXT;
```

## Description

- [VK\_PAST\_PRESENTATION\_TIMING\_ALLOW\_PARTIAL\_RESULTS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) specifies that [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html) **may** return partial results for presentation requests that have not completed all requested present stages.
- [VK\_PAST\_PRESENTATION\_TIMING\_ALLOW\_OUT\_OF\_ORDER\_RESULTS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagBitsEXT.html) specifies that [vkGetPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingEXT.html) **may** return results out of order with respect to the presentation order.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPastPresentationTimingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingFlagsEXT.html)
