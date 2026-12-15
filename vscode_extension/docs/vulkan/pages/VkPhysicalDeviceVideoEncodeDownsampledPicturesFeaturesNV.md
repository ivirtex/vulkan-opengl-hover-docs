[**VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV.html) — Structure describing the video encode downsampled picture features that can be supported by an implementation

The `VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_downsampled_pictures
typedef struct VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 videoEncodeDownsampledPictures;
} VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoEncodeDownsampledPictures` specifies that the implementation supports [video encode downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-pictures).

  > Support for `videoEncodeDownsampledPictures` does not indicate that all video encode profiles support downsampled pictures. Support for downsampled pictures for any specific video encode profile is subject to video-profile-specific capabilities.

## Description

If the `VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVideoEncodeDownsampledPicturesFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_video\_encode\_downsampled\_pictures](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_downsampled_pictures.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
