[**VkPresentStageFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) — Bitmask specifying stages of the image presentation process

Presenting an image to the user typically involves multiple stages. Bits which **can** be set to specify present stages are:

```c
// Provided by VK_EXT_present_timing
typedef enum VkPresentStageFlagBitsEXT {
    VK_PRESENT_STAGE_QUEUE_OPERATIONS_END_BIT_EXT = 0x00000001,
    VK_PRESENT_STAGE_REQUEST_DEQUEUED_BIT_EXT = 0x00000002,
    VK_PRESENT_STAGE_IMAGE_FIRST_PIXEL_OUT_BIT_EXT = 0x00000004,
    VK_PRESENT_STAGE_IMAGE_FIRST_PIXEL_VISIBLE_BIT_EXT = 0x00000008,
} VkPresentStageFlagBitsEXT;
```

## Description

- [VK\_PRESENT\_STAGE\_QUEUE\_OPERATIONS\_END\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) marks the end of the set of queue operations enqueued by [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) on the provided `VkQueue` for a presentation request.
- [VK\_PRESENT\_STAGE\_REQUEST\_DEQUEUED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) is the stage after which the presentation request has been dequeued from the swapchain’s internal presentation request queue, if any, as specified by the present mode associated with that request.
- [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_OUT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) is the stage after which data for the first pixel of the presentation request associated with the image has left the presentation engine for a display hardware.
- [VK\_PRESENT\_STAGE\_IMAGE\_FIRST\_PIXEL\_VISIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) is the stage after which a display hardware has made the first pixel visible for the presentation request associated with the image to be presented.

> The set of queue operations delimited by [VK\_PRESENT\_STAGE\_QUEUE\_OPERATIONS\_END\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagBitsEXT.html) includes the wait for the semaphores specified in [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)::`pWaitSemaphores`, if any, and any work implicitly enqueued by the implementation.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html)
