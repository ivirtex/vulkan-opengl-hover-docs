[**VkVideoEncodeDownsampledPicturesInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html) — Structure specifying downsampled pictures for a video encode operation

The `VkVideoEncodeDownsampledPicturesInfoNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef struct VkVideoEncodeDownsampledPicturesInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeDownsampleFactorFlagsNV downsampleFactors;
    uint32_t downsampledInputPictureCount;
    const VkVideoPictureResourceInfoKHR* pDownsampledInputPictures;
    VkVideoEncodeDownsamplingFilterClassNV filterClass;
    VkVideoEncodeDownsampledReferenceSourceFlagBitsNV referenceSource;
    VkVideoEncodeDownsampledPictureComponentFlagsNV components;
} VkVideoEncodeDownsampledPicturesInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `downsampleFactors` is a bitmask of [VkVideoEncodeDownsampleFactorFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) values specifying the [downsample factors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsample-factor) of the downsampled encode input pictures, which are the downsample factors of the video session.
- `downsampledInputPictureCount` is the number of elements in `pDownsampledInputPictures`, which equals the number of bits set in `downsampleFactors`.
- `pDownsampledInputPictures` is a pointer to an array of `downsampledInputPictureCount` [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html) structures specifying the [downsampled encode input pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-input-picture), one for each bit set in `downsampleFactors`, in increasing order of downsample factor: the element with index `0` specifies the downsampled encode input picture with the smallest downsample factor.
- `filterClass` is a [VkVideoEncodeDownsamplingFilterClassNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html) value specifying the [class of the filter](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampling-filter-class) used to produce the downsampled encode input pictures.
- `referenceSource` is a [VkVideoEncodeDownsampledReferenceSourceFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) value specifying the [source](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-source) of the downsampled reference pictures used and stored by the video encode operation, or [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) if it uses none.
- `components` is a bitmask of [VkVideoEncodeDownsampledPictureComponentFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagBitsNV.html) specifying the [color components](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture-components) of the downsampled encode input pictures produced by the application for the video encode operation that represent their full-resolution pictures.

## Description

A video encode operation specifies either a downsampled encode input picture for every downsample factor of the video session, by including this structure in the `pNext` chain of [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html), or none, by not including it. Whether a video encode operation includes this structure, and if it does, the values of its `referenceSource`, `components`, and `filterClass` members, form the [downsampled picture mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture-mode) of the video encode operation, which every reference picture it uses has to share.

If the `pNext` chain of [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html) includes a `VkVideoEncodeDownsampledPicturesInfoNV` structure, the video encode operation **may** use downsampled pictures, as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture-access](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture-access).

### Valid Usage

- `downsampleFactors` **must** not be `0`
- `downsampledInputPictureCount` **must** equal the number of bits set in `downsampleFactors`

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeDownsampleFactorFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagsNV.html), [VkVideoEncodeDownsampledPictureComponentFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureComponentFlagsNV.html), [VkVideoEncodeDownsampledReferenceSourceFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html), [VkVideoEncodeDownsamplingFilterClassNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsamplingFilterClassNV.html), [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html)
