[**VkVideoEncodeDownsampledPictureComponentFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagBitsNV.html) — Color components of downsampled pictures

Bits which **can** be set in [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html)::`components` and related members, specifying color components of [downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture), are:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef enum VkVideoEncodeDownsampledPictureComponentFlagBitsNV {
    VK_VIDEO_ENCODE_DOWNSAMPLED_PICTURE_COMPONENT_LUMA_BIT_NV = 0x00000001,
    VK_VIDEO_ENCODE_DOWNSAMPLED_PICTURE_COMPONENT_CHROMA_BIT_NV = 0x00000002,
} VkVideoEncodeDownsampledPictureComponentFlagBitsNV;
```

## Description

- [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURE\_COMPONENT\_LUMA\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagBitsNV.html) specifies the luma (Y′) component.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURE\_COMPONENT\_CHROMA\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagBitsNV.html) specifies the chroma (CB and CR) components.

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkVideoEncodeDownsampledPictureComponentFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagsNV.html)
