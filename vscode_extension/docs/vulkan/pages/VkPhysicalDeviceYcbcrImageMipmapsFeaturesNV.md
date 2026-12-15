[**VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV.html) — Structure describing mipmapped Y′CBCR image features that can be supported by an implementation

The `VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_ycbcr_image_mipmaps
typedef struct VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 ycbcrImageMipmaps;
} VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `ycbcrImageMipmaps` indicates that the implementation supports creating images with a format that requires [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-requiring-sampler-ycbcr-conversion) and has more than one mip level. The maximum number of mip levels supported for a particular format, image type, tiling, usage and set of creation flags is reported by [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html)::`maxMipLevels`. That maximum does not depend on which transfer, sampled, storage, and color or input attachment usages the usage includes, as described for [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html), so an image with more than one mip level supports each of those usages that an image created with the same parameters and one mip level supports. Every mip level and every array layer of such an image, level `0` included, is accessible to graphics and compute operations through an image view that selects exactly that one mip level and one array layer, as described for [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html). An application selects any supported number of levels, up to the number of levels in the complete mipmap chain, by specifying [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`mipLevels`. The dimensions of each level and of each of its planes, and the number of levels in the complete mipmap chain, are defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr).

  Image views that select more than one mip level or more than one array layer of such an image, for usages other than video coding and transfer usages, and sampling such an image with sampler Y′CBCR conversion through one image view that selects several mip levels, are optional. Their support depends on the format and on the other parameters an image is created with, and is reported by [VkYcbcrImageMipmapsImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkYcbcrImageMipmapsImageFormatPropertiesNV.html), as the [Y′CBCR mipmap properties](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-ycbcr-mipmap-properties) of the image. Without that support, an image view of such an image with more than one mip level, unless the usage of the image view is limited to video coding and transfer usages, selects exactly one mip level and one array layer, which **can** be any level and layer of the image, as described for [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html). Graphics and compute operations then access every mip level and array layer of such an image, level `0` included, through image views that each select one mip level and one array layer, and copy commands and video coding operations access them directly. Image views of images with one mip level are not affected, and **can** select several array layers.

## Description

If the `VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceYcbcrImageMipmapsFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_ycbcr\_image\_mipmaps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ycbcr_image_mipmaps.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
