[**VkVideoPictureResourceInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html) — Structure specifying the parameters of a video picture resource

The `VkVideoPictureResourceInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoPictureResourceInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkOffset2D codedOffset;
    VkExtent2D codedExtent;
    uint32_t baseArrayLayer;
    VkImageView imageViewBinding;
} VkVideoPictureResourceInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `codedOffset` is the offset in texels of the image subregion to use.
- `codedExtent` is the size in pixels of the coded image data.
- `baseArrayLayer` is the array layer of the image view specified in `imageViewBinding` to use as the video picture resource.
- `imageViewBinding` is an image view representing the video picture resource.

## Description

The image subresource referred to by such a structure is defined as the image array layer index specified in `baseArrayLayer` relative to the image subresource range the image view specified in `imageViewBinding` was created with, at the mip level specified by the [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html)::`subresourceRange.baseMipLevel` that the image view was created with. The dimensions of the image subresource are the dimensions of that mip level, as defined in [Image Mip Level Sizing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing); for a format that requires a sampler Y′CBCR conversion, the dimensions of that mip level and of each of its planes are as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr).

The meaning of the `codedOffset` and `codedExtent` depends on the command and context the video picture resource is used in, as well as on the used [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) and corresponding codec-specific semantics, as described later.

A video picture resource is uniquely defined by the image subresource referred to by an instance of this structure, together with the `codedOffset` and `codedExtent` members that identify the image subregion within the image subresource referenced corresponding to the video picture resource according to the particular codec-specific semantics.

Accesses to image data within a video picture resource happen at the granularity indicated by [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html)::`pictureAccessGranularity`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles). As a result, given an effective image subregion corresponding to a video picture resource, the actual image subregion accessed **may** be larger than that as it **may** include additional padding texels due to the picture access granularity. Any writes performed by video coding operations to such padding texels will result in [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) texel values.

Two video picture resources match if they refer to the same image subresource and they specify identical `codedOffset` and `codedExtent` values.

### Valid Usage

- `baseArrayLayer` **must** be less than the [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html)::`subresourceRange.layerCount` specified when the image view `imageViewBinding` was created

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html), [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html), [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html), [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html)
