[**VkYcbcrImageMipmapsImageFormatPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkYcbcrImageMipmapsImageFormatPropertiesNV.html) — Structure specifying how image views can access the mip levels of a Y′CBCR image

To determine how image views **can** access the mip levels of an image with one of the [formats that require a sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-requiring-sampler-ycbcr-conversion) and more than one mip level, add a [VkYcbcrImageMipmapsImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkYcbcrImageMipmapsImageFormatPropertiesNV.html) structure to the `pNext` chain of the [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html) structure in a call to `vkGetPhysicalDeviceImageFormatProperties2`.

The `VkYcbcrImageMipmapsImageFormatPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_ycbcr_image_mipmaps
typedef struct VkYcbcrImageMipmapsImageFormatPropertiesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 multiLevelViews;
    VkBool32 multiLevelYcbcrConversion;
    VkBool32 preciseLevelDimensions;
} VkYcbcrImageMipmapsImageFormatPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `multiLevelViews` specifies whether an image view of an image created with these parameters and more than one mip level **can** select more than one mip level and more than one array layer for any image view usage. This applies to image views with or without a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in their `pNext` chain and to [single-plane image views](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view). Such an image view accesses each level with its [multi-level view dimensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr-multi-level-views).
- `multiLevelYcbcrConversion` specifies whether such an image view with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in its `pNext` chain **can** select more than one mip level, which are sampled as described in [Image Level(s) Selection](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-image-level-selection).
- `preciseLevelDimensions` specifies whether such an image view accesses each level with the dimensions of the level itself, as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr), rather than with the dimensions the formula for conventional images gives, so that no level has an edge extension, as described in [multi-level view dimensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr-multi-level-views).

## Description

The values describe images created with the parameters of the query, including the external memory handle type in [VkPhysicalDeviceExternalImageFormatInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalImageFormatInfo.html), the DRM format modifier in [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html), the video profiles in [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html), and the image usage and creation flags, because whether texture hardware can address a range of mip levels depends on how the implementation lays out such an image, which **can** depend on all of them. If `format` does not require a sampler Y′CBCR conversion, or [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html)::`maxMipLevels` is `1`, all three members are [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html). If `multiLevelYcbcrConversion` or `preciseLevelDimensions` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `multiLevelViews` is also [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). `multiLevelYcbcrConversion` does not relax any requirement of the sampler Y′CBCR conversion or of the image view format; in particular, [VK\_SAMPLER\_MIPMAP\_MODE\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) requires the image view’s [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-view-format-features) to contain [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_LINEAR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).

The values that apply to a particular image are its [Y′CBCR mipmap properties](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-ycbcr-mipmap-properties).

## See Also

[VK\_NV\_ycbcr\_image\_mipmaps](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ycbcr_image_mipmaps.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
