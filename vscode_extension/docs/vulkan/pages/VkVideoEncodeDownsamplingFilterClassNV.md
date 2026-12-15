[**VkVideoEncodeDownsamplingFilterClassNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html) — Class of the filter used to produce downsampled pictures

Possible downsampling filter classes are:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef enum VkVideoEncodeDownsamplingFilterClassNV {
    VK_VIDEO_ENCODE_DOWNSAMPLING_FILTER_CLASS_LOW_PASS_NV = 0,
    VK_VIDEO_ENCODE_DOWNSAMPLING_FILTER_CLASS_POINT_SAMPLED_NV = 1,
} VkVideoEncodeDownsamplingFilterClassNV;
```

## Description

- [VK\_VIDEO\_ENCODE\_DOWNSAMPLING\_FILTER\_CLASS\_LOW\_PASS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html) specifies that each sample of each color component of a downsampled picture is a weighted combination of one or more samples of the same color component of the full-resolution picture, computed by a filter that attenuates spatial frequencies not representable at the reduced resolution.
- [VK\_VIDEO\_ENCODE\_DOWNSAMPLING\_FILTER\_CLASS\_POINT\_SAMPLED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html) specifies that each sample of each color component of a downsampled picture is a copy of one of the samples of the full-resolution picture that it [represents](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture).

> Filters of the [VK\_VIDEO\_ENCODE\_DOWNSAMPLING\_FILTER\_CLASS\_LOW\_PASS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html) class include averaging the samples that each sample of a downsampled picture represents and bilinear, bicubic, or Lanczos filters, computed with any arithmetic precision and rounding, applied in one step or as a chain of smaller reductions, such as successive 2x2 reductions.

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html)
