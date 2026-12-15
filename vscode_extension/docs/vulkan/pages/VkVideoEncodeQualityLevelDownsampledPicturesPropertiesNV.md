[**VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV.html) — Structure describing downsampled picture recommendations for a video encode quality level

When calling [vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR.html), the [VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV.html) structure **can** be included in the `pNext` chain of the [VkVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelPropertiesKHR.html) structure to retrieve recommendations for the use of downsampled pictures with the video encode quality level.

The `VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef struct VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 prefersDownsampledPictures;
    VkVideoEncodeDownsampledReferenceSourceFlagBitsNV preferredReferenceSource;
    VkVideoEncodeDownsampleFactorFlagsNV usedDownsampleFactors;
} VkVideoEncodeQualityLevelDownsampledPicturesPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `prefersDownsampledPictures` indicates whether the implementation recommends specifying [downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) to video encode operations using the video encode quality level.
- `preferredReferenceSource` is the [downsampled reference picture source](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-source) the implementation recommends for such video encode operations.
- `usedDownsampleFactors` is a bitmask of [VkVideoEncodeDownsampleFactorFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagBitsNV.html) values indicating the [downsample factors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsample-factor) whose downsampled pictures the analysis of the implementation uses with the video encode quality level.

## Description

If [VkVideoEncodeDownsampledPicturesCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilitiesNV.html)::`flags`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the video profile, does not include [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_PICTURES\_CAPABILITY\_DOWNSAMPLED\_INPUT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilityFlagBitsNV.html), then `prefersDownsampledPictures` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) and `usedDownsampleFactors` is `0`. Otherwise, `usedDownsampleFactors` only includes bits set in [VkVideoEncodeDownsampledPicturesCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilitiesNV.html)::`supportedDownsampleFactors`, and if `prefersDownsampledPictures` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), it is not `0`. If `prefersDownsampledPictures` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then `preferredReferenceSource` is [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html). Otherwise, `preferredReferenceSource` is either [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html) or one of the bits set in [VkVideoEncodeDownsampledPicturesCapabilitiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesCapabilitiesNV.html)::`supportedReferenceSources`.

> Specifying downsampled pictures is never required, and the implementation **may** ignore the downsampled pictures specified for any video encode operation. The video encode quality level of a video session **can** change with [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html), while [VK\_VIDEO\_SESSION\_CREATE\_ALLOW\_ENCODE\_DOWNSAMPLED\_PICTURES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) and the downsample factors of the video session are fixed at video session creation; therefore, applications need to consider every video encode quality level they intend to use when creating the video session, for example by using the union of their `usedDownsampleFactors` as the downsample factors of the video session.

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeDownsampleFactorFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampleFactorFlagsNV.html), [VkVideoEncodeDownsampledReferenceSourceFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html)
