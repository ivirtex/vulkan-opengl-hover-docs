[**VkVideoDecodeH264PictureLayoutFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html) — H.264 video decode picture layout flags

The H.264 video decode picture layout flags are defined as follows:

```c
// Provided by VK_KHR_video_decode_h264
typedef enum VkVideoDecodeH264PictureLayoutFlagBitsKHR {
    VK_VIDEO_DECODE_H264_PICTURE_LAYOUT_PROGRESSIVE_KHR = 0,
    VK_VIDEO_DECODE_H264_PICTURE_LAYOUT_INTERLACED_INTERLEAVED_LINES_BIT_KHR = 0x00000001,
    VK_VIDEO_DECODE_H264_PICTURE_LAYOUT_INTERLACED_SEPARATE_PLANES_BIT_KHR = 0x00000002,
} VkVideoDecodeH264PictureLayoutFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_PROGRESSIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html) specifies support for progressive content. This flag has the value `0`.
- [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_INTERLACED\_INTERLEAVED\_LINES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html) specifies support for or use of a picture layout for interlaced content where all lines belonging to the top field are decoded to the even-numbered lines within the picture resource, and all lines belonging to the bottom field are decoded to the odd-numbered lines within the picture resource.
- [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_INTERLACED\_SEPARATE\_PLANES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html) specifies support for or use of a picture layout for interlaced content where all lines belonging to a field are grouped together in a single image subregion, and the two fields comprising the frame **can** be stored in separate image subregions of the same image subresource or in separate image subresources.

## See Also

[VK\_KHR\_video\_decode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_h264.html), [VkVideoDecodeH264PictureLayoutFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagsKHR.html), [VkVideoDecodeH264ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264ProfileInfoKHR.html)
