[**VkImageViewCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html) — Structure specifying parameters of a newly created image view

The `VkImageViewCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageViewCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkImageViewCreateFlags flags;
    VkImage image;
    VkImageViewType viewType;
    VkFormat format;
    VkComponentMapping components;
    VkImageSubresourceRange subresourceRange;
} VkImageViewCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkImageViewCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) specifying additional parameters of the image view.
- `image` is a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) on which the view will be created.
- `viewType` is a [VkImageViewType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) value specifying the type of the image view.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) specifying the format and type used to interpret texel blocks of the image.
- `components` is a [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) structure specifying a remapping of color components (or of depth or stencil components after they have been converted into color components).
- `subresourceRange` is a [VkImageSubresourceRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceRange.html) structure selecting the set of mipmap levels and array layers to be accessible to the view.

## Description

Some of the `image` creation parameters are inherited by the view. In particular, image view creation inherits the implicit parameter `usage` specifying the allowed usages of the image view that, by default, takes the value of the corresponding `usage` parameter specified in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) at image creation time. The implicit `usage` **can** be overridden by adding a [VkImageViewUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsageCreateInfo.html) or [VkImageViewUsage2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsage2CreateInfoKHR.html) structure to the `pNext` chain, but the view usage **must** be a subset of the image usage. If `image` has a depth-stencil format and was created with a [VkImageStencilUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfo.html) structure included in the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), the usage is calculated based on the `subresourceRange.aspectMask` provided:

- If `aspectMask` includes only [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), the implicit `usage` is equal to [VkImageStencilUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfo.html)::`stencilUsage`.
- If `aspectMask` includes only [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), the implicit `usage` is equal to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage`.
- If both aspects are included in `aspectMask`, the implicit `usage` is equal to the intersection of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage` and [VkImageStencilUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfo.html)::`stencilUsage`.

If `image` is a 3D image, its Z range **can** be restricted to a subset by adding a [VkImageViewSlicedCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSlicedCreateInfoEXT.html) to the `pNext` chain.

If `image` was not created with [VK\_IMAGE\_CREATE\_MUTABLE\_FORMAT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), `format` **must** equal the `format` used to create `image`.

If `image` was created with [VK\_IMAGE\_CREATE\_MUTABLE\_FORMAT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), `format` **can** be set to a different format as follows:

- If `image` was created with the [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag and `format` is an uncompressed format, it **must** be [*size-compatible*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-size-compatibility) with the `format` used to create `image`.
- If creating a [single-plane view](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view), `format` **must** equal one of the [*plane view formats*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view).
- If creating a [multi-plane view](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-multi-plane-view), `format` **must** equal the `format` used to create `image`.
- Otherwise, `format` **must** be [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes) with the `format` of `image`.

Views of compatible formats will have the same mapping between texel coordinates and memory locations irrespective of the `format`, with only the interpretation of the bit pattern changing.

> Values intended to be used with one view format **may** not be exactly preserved when written or read through a different format. For example, an integer value that happens to have the bit pattern of a floating-point denorm or NaN **may** be flushed or canonicalized when written or read through a view with a floating-point format. Similarly, a value written through a signed normalized format that has a bit pattern exactly equal to -2b **may** be changed to -2b + 1 as described in [Conversion from Normalized Fixed-Point to Floating-Point](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-fixedfpconv).

The texel dimensions of the view are derived as follows:

- If `image` was created with the [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag and `format` is an uncompressed format, the dimensions equal the dimensions of the selected mip level divided by the compressed texel block size and rounded up.
- If creating a [single-plane view](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view), the dimensions equal the [*plane view dimensions*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view).
- Otherwise, the dimensions are equal to the dimensions of the selected mip level as defined in [Image Mip Level Sizing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing).

If `subresourceRange.aspectMask` is one of the [multi-planar aspect mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar-image-aspect) bits, a single-plane image view will be created. The `image` of a single-plane view **must** have been created with a [multi-planar format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar) and the [VK\_IMAGE\_CREATE\_MUTABLE\_FORMAT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) create flag.

The set of *plane view formats* for the plane is the [compatible plane format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatible-planes) and the formats [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes) with it.

The *plane view dimensions* are the dimensions of that plane at the mip level selected by `subresourceRange.baseMipLevel`, as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr). For an image view that selects more than one mip level, they are the [multi-level view dimensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr-multi-level-views) of that plane at that level.

The plane view’s aspect mask is considered to be equivalent to [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) when used as a framebuffer attachment.

If the `format` of the `image` is a [multi-planar format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar) and `subresourceRange.aspectMask` is equal to [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), a multi-plane image view will be created.

The [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) `components` member describes a remapping from components of the image to components of the vector returned by shader image instructions. This remapping **must** be the identity swizzle for any `VkImageView` used with a combined image sampler that enables [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion), input attachment descriptors, framebuffer attachments, and storage image descriptors.

Image views with [formats that require YCBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-requiring-sampler-ycbcr-conversion) and `usage` containing [VK\_IMAGE\_USAGE\_SAMPLED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [external formats](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats) **must** be created with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in the `pNext` chain to be used with sampling. Any image view created with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in the `pNext` chain **must** only be sampled using a sampler with an identically defined [VkSamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversion.html). When used in a [video coding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding) operation, the specified [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) has no effect.

Every mip level, level `0` included, and every array layer of an image that has one of the [formats that require a sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-requiring-sampler-ycbcr-conversion) and more than one mip level is accessible to graphics and compute operations through an image view that selects exactly that one mip level and one array layer. Such an image view **can** have any usage the image was created with, under the same requirements as an image view of an image with one mip level. This applies to image views with or without a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in the `pNext` chain, and to image views that select an individual plane as described in [image view creation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#image-views-plane-view).

The *Y′CBCR mipmap properties* of an image with one of these formats and more than one mip level are three values, `multiLevelViews`, `multiLevelYcbcrConversion`, and `preciseLevelDimensions`. Each is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the member of the same name is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) in the [VkYcbcrImageMipmapsImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkYcbcrImageMipmapsImageFormatPropertiesNV.html) structure returned by every call to [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) that defines `imageCreateImageFormatPropertiesList` in [Image Creation Limits](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-creation-limits) for the parameters the image was created with, with that structure in the `pNext` chain of [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html), and [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) otherwise. They therefore depend on all of the parameters the image was created with, including its external memory handle types, as its [Image Creation Limits](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-creation-limits) do.

An image view of an image with one of these formats and more than one mip level selects more than one mip level or more than one array layer only if its `usage` contains no usage other than the video coding usages of [video picture resources](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) and the transfer usages, or if `multiLevelViews` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) in the image’s Y′CBCR mipmap properties, as specified in the valid usage of [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html). Otherwise, graphics and compute operations access the array layers of each level of such an image, level `0` included, through one image view per array layer. For a video coding operation, a video picture resource refers only to the image view’s `subresourceRange.baseMipLevel`, irrespective of the image view’s `subresourceRange.levelCount`. An image view with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure in the `pNext` chain selects several mip levels, to be sampled as described in [Image Level(s) Selection](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-image-level-selection), only if `multiLevelYcbcrConversion` is also [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) in the image’s Y′CBCR mipmap properties. Image views of an image with one mip level, including image views that select several of its array layers, are not affected by these restrictions.

| Image View Type | Compatible Image Types |
|---|---|
| [VK\_IMAGE\_VIEW\_TYPE\_1D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_1D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_1D\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_1D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) , [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_2D\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) , [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_CUBE](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_CUBE\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |
| [VK\_IMAGE\_VIEW\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) | [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) |

Table 1. Image Type and Image View Type Compatibility Requirements

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html), [VkImageSubresourceRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceRange.html), [VkImageViewCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlags.html), [VkImageViewType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateImageView](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImageView.html)
