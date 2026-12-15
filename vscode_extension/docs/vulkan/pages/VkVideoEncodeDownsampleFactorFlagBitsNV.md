[**VkVideoEncodeDownsampleFactorFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) — Downsample factors of downsampled pictures

The ratio between the resolution of a full-resolution picture and that of a downsampled picture representing it is its *downsample factor*. Possible downsample factors are:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef enum VkVideoEncodeDownsampleFactorFlagBitsNV {
    VK_VIDEO_ENCODE_DOWNSAMPLE_FACTOR_2X2_BIT_NV = 0x00000001,
    VK_VIDEO_ENCODE_DOWNSAMPLE_FACTOR_4X4_BIT_NV = 0x00000002,
    VK_VIDEO_ENCODE_DOWNSAMPLE_FACTOR_8X8_BIT_NV = 0x00000004,
    VK_VIDEO_ENCODE_DOWNSAMPLE_FACTOR_16X16_BIT_NV = 0x00000008,
} VkVideoEncodeDownsampleFactorFlagBitsNV;
```

## Description

- [VK\_VIDEO\_ENCODE\_DOWNSAMPLE\_FACTOR\_2X2\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) specifies that the horizontal and vertical resolution are both reduced by a factor of two.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLE\_FACTOR\_4X4\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) specifies that the horizontal and vertical resolution are both reduced by a factor of four.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLE\_FACTOR\_8X8\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) specifies that the horizontal and vertical resolution are both reduced by a factor of eight.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLE\_FACTOR\_16X16\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) specifies that the horizontal and vertical resolution are both reduced by a factor of sixteen.

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkVideoEncodeDownsampleFactorFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagsNV.html)
