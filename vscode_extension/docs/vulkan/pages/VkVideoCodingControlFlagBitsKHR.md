[**VkVideoCodingControlFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) — Video coding control flags

Bits which **can** be set in [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)::`flags`, specifying the video coding control parameters to be modified, are:

```c
// Provided by VK_KHR_video_queue
typedef enum VkVideoCodingControlFlagBitsKHR {
    VK_VIDEO_CODING_CONTROL_RESET_BIT_KHR = 0x00000001,
  // Provided by VK_KHR_video_encode_queue
    VK_VIDEO_CODING_CONTROL_ENCODE_RATE_CONTROL_BIT_KHR = 0x00000002,
  // Provided by VK_KHR_video_encode_queue
    VK_VIDEO_CODING_CONTROL_ENCODE_QUALITY_LEVEL_BIT_KHR = 0x00000004,
} VkVideoCodingControlFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_CODING\_CONTROL\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) specifies a request for the bound video session to be reset before other coding control parameters are applied.
- [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) specifies that the coding control parameters include video encode rate control parameters (see [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html)).
- [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_QUALITY\_LEVEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) specifies that the coding control parameters include video encode quality level parameters (see [VkVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelInfoKHR.html)).

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkVideoCodingControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagsKHR.html)
