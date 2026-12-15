[**VkVideoSessionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html) — Opaque handle to a video session object

Video sessions are objects that represent and maintain the state needed to perform video decode or encode operations using a specific video profile.

In case of video encode profiles this includes the current [rate control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control) configuration and the currently set [video encode quality level](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quality-level).

Video sessions are represented by `VkVideoSessionKHR` handles:

```c
// Provided by VK_KHR_video_queue
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkVideoSessionKHR)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html), [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html), [vkBindVideoSessionMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindVideoSessionMemoryKHR.html), [vkCreateVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateVideoSessionKHR.html), [vkDestroyVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyVideoSessionKHR.html), [vkGetVideoSessionMemoryRequirementsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetVideoSessionMemoryRequirementsKHR.html)
