[**VkVideoEncodeContentFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagBitsKHR.html) — Video encode content flags

The following bits **can** be specified in [VkVideoEncodeUsageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageInfoKHR.html)::`videoContentHints` as a hint about the encoded video content:

```c
// Provided by VK_KHR_video_encode_queue
typedef enum VkVideoEncodeContentFlagBitsKHR {
    VK_VIDEO_ENCODE_CONTENT_DEFAULT_KHR = 0,
    VK_VIDEO_ENCODE_CONTENT_CAMERA_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_CONTENT_DESKTOP_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_CONTENT_RENDERED_BIT_KHR = 0x00000004,
} VkVideoEncodeContentFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_CONTENT\_CAMERA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagBitsKHR.html) specifies that video encoding is intended to be used to encode camera content.
- [VK\_VIDEO\_ENCODE\_CONTENT\_DESKTOP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagBitsKHR.html) specifies that video encoding is intended to be used to encode desktop content.
- [VK\_VIDEO\_ENCODE\_CONTENT\_RENDERED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagBitsKHR.html) specifies that video encoding is intended to be used to encode rendered (e.g. game) content.

> There are no restrictions on the combination of bits that **can** be specified by the application. However, applications **should** use reasonable combinations in order for the implementation to be able to select the most appropriate mode of operation for the particular content type.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkVideoEncodeContentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeContentFlagsKHR.html)
