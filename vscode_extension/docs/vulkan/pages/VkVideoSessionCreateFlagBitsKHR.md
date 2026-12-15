[**VkVideoSessionCreateFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) — Video session creation flags

Bits which **can** be set in [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`flags` are:

```c
// Provided by VK_KHR_video_queue
typedef enum VkVideoSessionCreateFlagBitsKHR {
    VK_VIDEO_SESSION_CREATE_PROTECTED_CONTENT_BIT_KHR = 0x00000001,
  // Provided by VK_KHR_video_encode_queue
    VK_VIDEO_SESSION_CREATE_ALLOW_ENCODE_PARAMETER_OPTIMIZATIONS_BIT_KHR = 0x00000002,
  // Provided by VK_KHR_video_maintenance1
    VK_VIDEO_SESSION_CREATE_INLINE_QUERIES_BIT_KHR = 0x00000004,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_VIDEO_SESSION_CREATE_ALLOW_ENCODE_QUANTIZATION_DELTA_MAP_BIT_KHR = 0x00000008,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_VIDEO_SESSION_CREATE_ALLOW_ENCODE_EMPHASIS_MAP_BIT_KHR = 0x00000010,
  // Provided by VK_KHR_video_decode_queue with VK_KHR_video_maintenance2
    VK_VIDEO_SESSION_CREATE_INLINE_SESSION_PARAMETERS_BIT_KHR = 0x00000020,
  // Provided by VK_NV_video_encode_downsampled_pictures
    VK_VIDEO_SESSION_CREATE_ALLOW_ENCODE_DOWNSAMPLED_PICTURES_BIT_NV = 0x00000080,
} VkVideoSessionCreateFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_SESSION\_CREATE\_PROTECTED\_CONTENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that the video session uses protected video content.
- [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_PARAMETER\_OPTIMIZATIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that the implementation is allowed to [override](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) video session parameters and other codec-specific encoding parameters to optimize video encode operations based on the use case information specified in the [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) and the used [video encode quality level](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quality-level).

  > Not specifying [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_PARAMETER\_OPTIMIZATIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) does not guarantee that the implementation will not do any codec-specific parameter overrides, as certain overrides are necessary for the correct operation of the video encoder implementation due to limitations to the available encoding tools on that implementation. This flag, however, enables the implementation to apply further optimizing overrides.
- [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_QUERIES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that queries within video coding scopes using the created video session are [executed inline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-inline-queries) with video coding operations.
- [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that the video session **can** be used to encode pictures with [quantization delta maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-delta-map).
- [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that the video session **can** be used to encode pictures with [emphasis maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-emphasis-map).
- [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_SESSION\_PARAMETERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that the application **can** specify video session parameters inline with video decode operations instead of sourcing them from the bound [video session parameters](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-session-parameters) object.
- [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_DOWNSAMPLED\_PICTURES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) specifies that [downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) **can** be specified to video encode operations issued using the video session.

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkVideoSessionCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagsKHR.html)
