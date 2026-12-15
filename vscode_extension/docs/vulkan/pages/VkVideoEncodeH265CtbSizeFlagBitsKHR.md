[**VkVideoEncodeH265CtbSizeFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) — Supported CTB sizes for H.265 video encode

Bits which **may** be set in [VkVideoEncodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilitiesKHR.html)::`ctbSizes`, indicating the CTB sizes supported by the implementation, are:

```c
// Provided by VK_KHR_video_encode_h265
typedef enum VkVideoEncodeH265CtbSizeFlagBitsKHR {
    VK_VIDEO_ENCODE_H265_CTB_SIZE_16_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_H265_CTB_SIZE_32_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_H265_CTB_SIZE_64_BIT_KHR = 0x00000004,
} VkVideoEncodeH265CtbSizeFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_H265\_CTB\_SIZE\_16\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) specifies that a CTB size of 16x16 is supported.
- [VK\_VIDEO\_ENCODE\_H265\_CTB\_SIZE\_32\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) specifies that a CTB size of 32x32 is supported.
- [VK\_VIDEO\_ENCODE\_H265\_CTB\_SIZE\_64\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) specifies that a CTB size of 64x64 is supported.

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkVideoEncodeH265CtbSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagsKHR.html)
