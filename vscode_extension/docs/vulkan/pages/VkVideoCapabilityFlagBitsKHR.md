[**VkVideoCapabilityFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagBitsKHR.html) — Video decode and encode capability bits

Bits which **can** be set in [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html)::`flags` are:

```c
// Provided by VK_KHR_video_queue
typedef enum VkVideoCapabilityFlagBitsKHR {
    VK_VIDEO_CAPABILITY_PROTECTED_CONTENT_BIT_KHR = 0x00000001,
    VK_VIDEO_CAPABILITY_SEPARATE_REFERENCE_IMAGES_BIT_KHR = 0x00000002,
} VkVideoCapabilityFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_CAPABILITY\_PROTECTED\_CONTENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagBitsKHR.html) specifies that video sessions support producing and consuming protected content.
- [VK\_VIDEO\_CAPABILITY\_SEPARATE\_REFERENCE\_IMAGES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagBitsKHR.html) indicates that the [video picture resources](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) associated with the [DPB slots](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) of a video session **can** be backed by separate `VkImage` objects. If this capability flag is not present, then all DPB slots of a video session **must** be associated with video picture resources backed by the same `VkImage` object (e.g. using different layers of the same image).

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkVideoCapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilityFlagsKHR.html)
