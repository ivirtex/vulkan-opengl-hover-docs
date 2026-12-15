[**VkVideoEncodeH265TransformBlockSizeFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html) — Supported transform block sizes for H.265 video encode

Bits which **may** be set in [VkVideoEncodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilitiesKHR.html)::`transformBlockSizes`, indicating the transform block sizes supported by the implementation, are:

```c
// Provided by VK_KHR_video_encode_h265
typedef enum VkVideoEncodeH265TransformBlockSizeFlagBitsKHR {
    VK_VIDEO_ENCODE_H265_TRANSFORM_BLOCK_SIZE_4_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_H265_TRANSFORM_BLOCK_SIZE_8_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_H265_TRANSFORM_BLOCK_SIZE_16_BIT_KHR = 0x00000004,
    VK_VIDEO_ENCODE_H265_TRANSFORM_BLOCK_SIZE_32_BIT_KHR = 0x00000008,
} VkVideoEncodeH265TransformBlockSizeFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_H265\_TRANSFORM\_BLOCK\_SIZE\_4\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html) specifies that a transform block size of 4x4 is supported.
- [VK\_VIDEO\_ENCODE\_H265\_TRANSFORM\_BLOCK\_SIZE\_8\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html) specifies that a transform block size of 8x8 is supported.
- [VK\_VIDEO\_ENCODE\_H265\_TRANSFORM\_BLOCK\_SIZE\_16\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html) specifies that a transform block size of 16x16 is supported.
- [VK\_VIDEO\_ENCODE\_H265\_TRANSFORM\_BLOCK\_SIZE\_32\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagBitsKHR.html) specifies that a transform block size of 32x32 is supported.

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkVideoEncodeH265TransformBlockSizeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265TransformBlockSizeFlagsKHR.html)
