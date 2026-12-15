[**VkVideoEncodeDownsampledPicturesSessionCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesSessionCreateInfoNV.html) — Structure specifying the downsample factors of a video session

The application specifies the [downsample factors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-session-factors) of a video session created with [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_DOWNSAMPLED\_PICTURES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) by including a `VkVideoEncodeDownsampledPicturesSessionCreateInfoNV` structure in the `pNext` chain of [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html).

The `VkVideoEncodeDownsampledPicturesSessionCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef struct VkVideoEncodeDownsampledPicturesSessionCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeDownsampleFactorFlagsNV downsampleFactors;
} VkVideoEncodeDownsampledPicturesSessionCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `downsampleFactors` is a bitmask of [VkVideoEncodeDownsampleFactorFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) values specifying the downsample factors of the video session.

## Description

The implementation **may** use the downsample factors to prepare the state of its analysis, which **may** be reflected in the memory requirements reported by [vkGetVideoSessionMemoryRequirementsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetVideoSessionMemoryRequirementsKHR.html). The filter class, the reference source, and the color components of downsampled pictures are specified per video encode operation, in [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html).

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeDownsampleFactorFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagsNV.html)
