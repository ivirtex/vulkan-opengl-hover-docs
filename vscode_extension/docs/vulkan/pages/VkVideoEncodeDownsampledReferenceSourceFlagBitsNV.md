[**VkVideoEncodeDownsampledReferenceSourceFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) — Sources of downsampled reference pictures

The sources of [downsampled reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-picture) are defined with the following enums:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef enum VkVideoEncodeDownsampledReferenceSourceFlagBitsNV {
    VK_VIDEO_ENCODE_DOWNSAMPLED_REFERENCE_SOURCE_NONE_NV = 0,
    VK_VIDEO_ENCODE_DOWNSAMPLED_REFERENCE_SOURCE_IMPLEMENTATION_BIT_NV = 0x00000004,
} VkVideoEncodeDownsampledReferenceSourceFlagBitsNV;
```

## Description

- [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) specifies that no downsampled reference pictures are used or stored.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_IMPLEMENTATION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) specifies that the implementation keeps the downsampled reference pictures in the [downsampled reference storage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage) of the image subresources of the reference pictures, with the contents described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage-contents](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage-contents).

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html), [VkVideoEncodeDownsampledReferenceSourceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagsNV.html), [VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV.html)
